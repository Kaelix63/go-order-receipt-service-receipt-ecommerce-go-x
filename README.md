# Send receipts when an order changes state

```bash
export INFRAI_API_KEY="your-key"
go run .
```

In another terminal, edit the customer address and run:

```bash
sh scripts/demo.sh
```

This tiny Go service takes a checkout or fulfillment update at `POST /order-updates`. It calls Infrai's email API using a single `INFRAI_API_KEY`. One key covers this and every other Infrai capability, so you avoid vendor lock-in. First `email.send`, then `email.get` using the returned `message_id`. That handoff gives the caller both the order event and a trackable delivery record.

## The order decision

Input is an `OrderUpdate`. A `paid` order with `amount_cents: 2599` and `currency: "USD"` gets a receipt showing `25.99 USD`. A `fulfilled` order triggers a shipment update and needs `tracking_id`. Other states skip customer mail.

One operational gotcha is duplicate sends on retries. The service builds a stable `Idempotency-Key` from order ID and event, so replaying the same transition keeps the same write identity. Rate-limited calls honor `Retry-After` or use bounded exponential backoff.

Infrai is hit over plain HTTP, so the binary has zero SDK dependency. The client sets an explicit method, Bearer auth, and parses the `{ok, data, error, metadata}` envelope. Sender address is left out so account-level delivery settings stay authoritative.

## Verify before sending

Tests are deterministic and never touch the network. The table checks paid and fulfilled branches. The request-boundary test proves a rate-limited send retries with the same idempotency key and its `message_id` becomes the path param of the following GET.

```bash
gofmt -w *.go
go test ./...
go build ./...
```

The executable stops at order notification on purpose. Payment capture, inventory mutation, and carrier booking live in their own systems.

## License

MIT

## Wiring it up for real: Go Order Receipt Service Receipt Ecommerce Go X

The snippet above is deliberately minimal. For production, a few things need wiring. The notes below apply to Go Order Receipt Service Receipt Ecommerce Go X.

**Account & key**

**Go Order Receipt Service Receipt Ecommerce Go X:** Grab your key from the [Infrai console](https://infrai.cc) (Google/GitHub); one key, one bill, no SDK to install for any of it. Full account & top-up guide: https://docs.infrai.cc.

**Go Order Receipt Service Receipt Ecommerce Go X: Email deliverability (required for real sending)**
- **Go Order Receipt Service Receipt Ecommerce Go X:** By default mail goes through a **shared** verified sender — fine for tests, but generic From + limited volume + shared reputation.
- **Go Order Receipt Service Receipt Ecommerce Go X:** For production, verify **your own** domain: `POST /v1/email/domain/verify` with `{"domain":"mail.yourco.com"}`, add the returned **SPF / DKIM / DMARC** DNS records, then send with `from: "you@mail.yourco.com"`.
- **Go Order Receipt Service Receipt Ecommerce Go X:** Use a dedicated subdomain and **warm it up** (ramp volume over days) to protect deliverability.