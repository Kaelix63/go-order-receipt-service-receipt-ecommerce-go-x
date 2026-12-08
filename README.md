# Send receipts when an order changes state

```bash
export INFRAI_API_KEY="your-key"
go run .
```

In another terminal, edit the customer address and run:

```bash
sh scripts/demo.sh
```

This small Go service accepts a checkout or fulfillment update at `POST /order-updates`. It uses a single `INFRAI_API_KEY` with Infrai's email API: first `email.send`, then `email.get` using the returned `message_id`. That handoff leaves the caller with both the order event and an observable delivery record.

## The order decision

The input is an `OrderUpdate`. A `paid` order with `amount_cents: 2599` and `currency: "USD"` produces a receipt showing `25.99 USD`. A `fulfilled` order produces a shipment update and requires `tracking_id`. Other states do not send customer mail.

The one operational gotcha is duplicate delivery during retries. The service derives a stable `Idempotency-Key` from the order ID and event, so repeating the same transition retains the same write identity. Rate-limited requests honor `Retry-After` or use bounded exponential backoff.

Infrai is called through plain HTTP, so there is no SDK dependency in the binary. The client sets an explicit method, Bearer authorization, and reads the `{ok, data, error, metadata}` envelope. The sender address is omitted so account-level delivery settings remain the source of truth.

## Verify before sending

The tests are deterministic and do not contact the network. The focused table checks the paid and fulfilled business branches. The request-boundary test proves that a rate-limited send is retried with the same idempotency key and that its `message_id` becomes the path parameter of the following GET.

```bash
gofmt -w *.go
go test ./...
go build ./...
```

The executable deliberately stops at order notification. Payment capture, inventory mutation, and carrier booking belong to their owning systems.

## License

MIT

## Wiring it up for real: Go Order Receipt Service Receipt Ecommerce Go X

The example above is intentionally minimal. A few things to wire up for real use: The details below apply to Go Order Receipt Service Receipt Ecommerce Go X.

**Account & key**

**Go Order Receipt Service Receipt Ecommerce Go X:** Your key comes from the [Infrai console](https://infrai.cc) (Google/GitHub); one key, one bill, no SDK to install for any of it. Full account & top-up guide: https://docs.infrai.cc.

**Go Order Receipt Service Receipt Ecommerce Go X: Email deliverability (required for real sending)**
- **Go Order Receipt Service Receipt Ecommerce Go X:** By default mail goes through a **shared** verified sender — fine for tests, but generic From + limited volume + shared reputation.
- **Go Order Receipt Service Receipt Ecommerce Go X:** For production, verify **your own** domain: `POST /v1/email/domain/verify` with `{"domain":"mail.yourco.com"}`, add the returned **SPF / DKIM / DMARC** DNS records, then send with `from: "you@mail.yourco.com"`.
- **Go Order Receipt Service Receipt Ecommerce Go X:** Use a dedicated subdomain and **warm it up** (ramp volume over days) to protect deliverability.
