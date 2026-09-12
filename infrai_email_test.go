package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestReceiptSenderHandoff(t *testing.T) {
	var posts int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Fatal("missing bearer authorization")
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/email/send":
			posts++
			if posts == 1 {
				w.Header().Set("Retry-After", "0")
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			if r.Header.Get("Idempotency-Key") == "" {
				t.Fatal("missing idempotency key")
			}
			var body map[string]any
			json.NewDecoder(r.Body).Decode(&body)
			if len(body) != 3 || body["to"] != "buyer@example.com" || body["subject"] == "" || body["html"] == "" {
				t.Fatalf("send body = %#v", body)
			}
			json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": map[string]string{"message_id": "msg-42"}, "metadata": map[string]string{"vendor": "mail"}})
		case r.Method == http.MethodGet && r.URL.Path == "/v1/email/get/msg-42":
			json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": map[string]string{"message_id": "msg-42"}})
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	client := &InfraiEmailClient{BaseURL: server.URL, APIKey: "test-key", HTTP: server.Client(), Sleep: func(context.Context, time.Duration) error { return nil }}
	got, err := (ReceiptSender{Email: client}).Process(context.Background(), OrderUpdate{"O-42", "Buyer", "buyer@example.com", "paid", 4990, "USD", ""})
	if err != nil {
		t.Fatal(err)
	}
	if posts != 2 || got.MessageID != "msg-42" || got.Event != "receipt" {
		t.Fatalf("posts = %d, receipt = %#v", posts, got)
	}
}
