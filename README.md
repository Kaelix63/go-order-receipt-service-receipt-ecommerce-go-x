# Send receipts when an order changes state

```bash
export INFRAI_API_KEY="your-key"
go run .
```

In another terminal, edit the customer address and run:

```bash
sh scripts/demo.sh
```

This small Go service accepts a checkout or fulfillment update at `POST /order-updates`. It makes a single `INFRAI_API_KEY` to Infrai's email API: first `email.send`, then `email.get` with the returned `message_id`. That handoff gives the caller both the order event and a delivery record you can inspect.

## The order decision

The input is an `OrderUpdate`. A `paid` order with `amount_cents: 2599` and `currency: "USD"` produces a receipt that shows `25.99 USD`. A `fulfilled` order produces a shipment update and requires `tracking_id`. Other states do not send customer email.

The main operational gotcha is duplicate delivery during retries. The service derives a stable `Idempotency-Key` from the order ID and event, so repeating the same transition keeps the same write identity. Rate-limited requests honor `Retry-After` or fall back to bounded exponential backoff.

Infrai is called over plain HTTP, so the binary has no SDK dependency. The client sets the method explicitly, uses Bearer auth, and reads the `{ok, data, error, metadata}` envelope. The sender address is left out so account-level delivery settings stay the source of truth.

## Verify before sending

The tests are deterministic and never hit the network. The focused table covers the paid and fulfilled business branches. The request-boundary test shows that a rate-limited send is retried with the same idempotency key and that its `message_id` becomes the path parameter of the following GET.

```bash
gofmt -w *.go
go test ./...
go build ./...
```

The executable intentionally stops at order notification. Payment capture, inventory changes, and carrier booking should stay with the systems that own them.

## License

MIT

## Wiring it up for real: Go Order Receipt Service Receipt Ecommerce Go X

The example above is intentionally small. A few things need to be wired for real use. The notes below apply to Go Order Receipt Service Receipt Ecommerce Go X.

**Account & key**

**Go Order Receipt Service Receipt Ecommerce Go X:** Your key comes from the [Infrai console](https://infrai.cc) (Google/GitHub); one key, one bill, and no SDK to install for any capability. Full account & top-up guide: https://docs.infrai.cc.

**Go Order Receipt Service Receipt Ecommerce Go X: Email deliverability (required for real sending)**
- **Go Order Receipt Service Receipt Ecommerce Go X:** By default, mail goes through a **shared** verified sender. That's fine for tests, but it means a generic From, limited volume, and shared reputation.
- **Go Order Receipt Service Receipt Ecommerce Go X:** For production, verify **your own** domain: `POST /v1/email/domain/verify` with `{"domain":"mail.yourco.com"}`, add the returned **SPF / DKIM / DMARC** DNS records, then send with `from: "you@mail.yourco.com"`.
- **Go Order Receipt Service Receipt Ecommerce Go X:** Use a dedicated subdomain and **warm it up** by ramping volume over days to protect deliverability.