package main

import (
	"fmt"
	"html"
)

type OrderUpdate struct {
	OrderID     string `json:"order_id"`
	Customer    string `json:"customer"`
	Email       string `json:"email"`
	Status      string `json:"status"`
	AmountCents int64  `json:"amount_cents"`
	Currency    string `json:"currency"`
	TrackingID  string `json:"tracking_id,omitempty"`
}

type EmailIntent struct {
	To      string
	Subject string
	HTML    string
	Event   string
}

func emailFor(update OrderUpdate) (EmailIntent, error) {
	if update.OrderID == "" || update.Email == "" || update.Customer == "" {
		return EmailIntent{}, fmt.Errorf("order_id, customer, and email are required")
	}

	name := html.EscapeString(update.Customer)
	orderID := html.EscapeString(update.OrderID)
	switch update.Status {
	case "paid":
		if update.AmountCents <= 0 || update.Currency == "" {
			return EmailIntent{}, fmt.Errorf("paid orders require a positive amount_cents and currency")
		}
		amount := fmt.Sprintf("%.2f %s", float64(update.AmountCents)/100, html.EscapeString(update.Currency))
		return EmailIntent{
			To:      update.Email,
			Subject: "Receipt for order " + update.OrderID,
			HTML:    fmt.Sprintf("<p>Hello %s,</p><p>Payment received for order <strong>%s</strong>: %s.</p>", name, orderID, amount),
			Event:   "receipt",
		}, nil
	case "fulfilled":
		if update.TrackingID == "" {
			return EmailIntent{}, fmt.Errorf("fulfilled orders require tracking_id")
		}
		return EmailIntent{
			To:      update.Email,
			Subject: "Order " + update.OrderID + " has shipped",
			HTML:    fmt.Sprintf("<p>Hello %s,</p><p>Order <strong>%s</strong> has shipped. Tracking reference: %s.</p>", name, orderID, html.EscapeString(update.TrackingID)),
			Event:   "fulfillment_update",
		}, nil
	default:
		return EmailIntent{}, fmt.Errorf("status must be paid or fulfilled")
	}
}
