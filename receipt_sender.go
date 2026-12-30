package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

type InfraiClient struct {
	baseURL string
	key     string
	http    *http.Client
}

type envelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

func NewInfraiClient(baseURL, key string, client *http.Client) *InfraiClient {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &InfraiClient{baseURL: baseURL, key: key, http: client}
}

func (c *InfraiClient) call(ctx context.Context, method, path string, body any, requestID string) (json.RawMessage, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	for attempt := 0; attempt < 3; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", requestID)
		res, err := c.http.Do(req)
		if err != nil {
			return nil, err
		}
		raw, readErr := io.ReadAll(res.Body)
		res.Body.Close()
		if readErr != nil {
			return nil, readErr
		}
		var env envelope
		if err := json.Unmarshal(raw, &env); err != nil {
			return nil, fmt.Errorf("decode response: %w", err)
		}
		if res.StatusCode == http.StatusTooManyRequests && attempt < 2 {
			delay := time.Duration(1<<attempt) * 200 * time.Millisecond
			if seconds, parseErr := strconv.Atoi(res.Header.Get("Retry-After")); parseErr == nil && seconds > 0 {
				delay = time.Duration(seconds) * time.Second
			}
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, ctx.Err()
			case <-timer.C:
			}
			continue
		}
		if res.StatusCode >= 500 && attempt < 2 {
			continue
		}
		if !env.OK {
			return nil, fmt.Errorf("infrai request rejected (http %d): %s", res.StatusCode, string(env.Error))
		}
		return env.Data, nil
	}
	return nil, fmt.Errorf("request attempts exhausted")
}

func (c *InfraiClient) Publish(ctx context.Context, announcement Announcement) error {
	// infrai.realtime.publish is the one write used by the batch boundary.
	_, err := c.call(ctx, http.MethodPost, "/v1/realtime/publish", map[string]any{
		"channel": announcement.Channel, "event": announcement.Event,
		"data": announcement.Data, "account_id": announcement.AccountID,
	}, "announcement-"+announcement.BatchID)
	return err
}

func clientFromEnvironment() (*InfraiClient, error) {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("INFRAI_API_KEY is required")
	}
	base := os.Getenv("INFRAI_BASE_URL")
	if base == "" {
		base = "https://api.infrai.cc"
	}
	return NewInfraiClient(base, key, nil), nil
}
