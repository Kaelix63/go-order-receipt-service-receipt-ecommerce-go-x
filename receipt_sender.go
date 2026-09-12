package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

type ReceiptSender struct {
	Email *InfraiEmailClient
}

type DeliveryReceipt struct {
	OrderID   string          `json:"order_id"`
	Event     string          `json:"event"`
	MessageID string          `json:"message_id"`
	Delivery  json.RawMessage `json:"delivery"`
}

func (s ReceiptSender) Process(ctx context.Context, update OrderUpdate) (DeliveryReceipt, error) {
	intent, err := emailFor(update)
	if err != nil {
		return DeliveryReceipt{}, err
	}
	idempotencyKey := stableKey(update.OrderID, intent.Event)
	messageID, err := s.Email.Send(ctx, intent, idempotencyKey)
	if err != nil {
		return DeliveryReceipt{}, fmt.Errorf("send %s: %w", intent.Event, err)
	}
	delivery, err := s.Email.Get(ctx, messageID)
	if err != nil {
		return DeliveryReceipt{}, fmt.Errorf("read delivery %s: %w", messageID, err)
	}
	return DeliveryReceipt{update.OrderID, intent.Event, messageID, delivery}, nil
}

func stableKey(orderID, event string) string {
	sum := sha256.Sum256([]byte(orderID + ":" + event))
	return "order-email-" + hex.EncodeToString(sum[:16])
}
