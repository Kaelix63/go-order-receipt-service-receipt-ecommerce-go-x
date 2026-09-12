package main

import (
	"strings"
	"testing"
)

func TestEmailForOrderState(t *testing.T) {
	tests := []struct {
		name      string
		update    OrderUpdate
		wantEvent string
		wantText  string
		wantErr   string
	}{
		{"paid becomes receipt", OrderUpdate{"A-104", "Ava", "ava@example.com", "paid", 2599, "USD", ""}, "receipt", "25.99 USD", ""},
		{"fulfilled becomes shipment update", OrderUpdate{"A-105", "Bo", "bo@example.com", "fulfilled", 2599, "USD", "TRACK-7"}, "fulfillment_update", "TRACK-7", ""},
		{"fulfillment needs tracking", OrderUpdate{"A-106", "Cal", "cal@example.com", "fulfilled", 2599, "USD", ""}, "", "", "tracking_id"},
		{"pending sends nothing", OrderUpdate{"A-107", "Dee", "dee@example.com", "pending", 2599, "USD", ""}, "", "", "paid or fulfilled"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := emailFor(test.update)
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) {
					t.Fatalf("error = %v, want text %q", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Event != test.wantEvent || !strings.Contains(got.HTML, test.wantText) {
				t.Fatalf("intent = %#v", got)
			}
		})
	}
}
