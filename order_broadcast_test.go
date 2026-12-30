package main

import "testing"

func TestBuildAnnouncement(t *testing.T) {
	tests := []struct {
		name                               string
		order                              Order
		wantChannel, wantEvent, wantStatus string
		wantErr                            bool
	}{
		{"fulfilled receipt", Order{ID: "o-1", CustomerID: "c-1", Status: "fulfilled"}, "members-shop", "order.updated", "fulfilled", false},
		{"missing status", Order{ID: "o-2", CustomerID: "c-2"}, "", "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := BuildAnnouncement(tt.order, "shop")
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && (got.Channel != tt.wantChannel || got.Event != tt.wantEvent || got.Data["status"] != tt.wantStatus) {
				t.Fatalf("announcement = %+v", got)
			}
		})
	}
}
