package main

import (
	"context"
	"encoding/json"
	"fmt"
)

type Order struct{ ID, CustomerID, Status string }
type Announcement struct {
	Channel, Event, AccountID, BatchID string
	Data                               map[string]string
}

func BuildAnnouncement(order Order, accountID string) (Announcement, error) {
	if order.ID == "" || order.CustomerID == "" || order.Status == "" {
		return Announcement{}, fmt.Errorf("order requires id, customer, and status")
	}
	return Announcement{Channel: "members-" + accountID, Event: "order.updated", AccountID: accountID, BatchID: order.ID,
		Data: map[string]string{"order_id": order.ID, "customer_id": order.CustomerID, "status": order.Status}}, nil
}

func BroadcastOrder(ctx context.Context, client *InfraiClient, order Order, accountID string) error {
	a, err := BuildAnnouncement(order, accountID)
	if err != nil {
		return err
	}
	return client.Publish(ctx, a)
}

func encodeAnnouncement(a Announcement) ([]byte, error) { return json.Marshal(a) }
