# Broadcast order updates to members

Start with the batch boundary: set `INFRAI_API_KEY`, then run `go run .`. The program models one order moving through fulfillment and publishes the resulting receipt-shaped update to every member channel for the account.

## The runnable path

`main.go` supplies an `Order`. `BuildAnnouncement` turns its three fields into a stable event payload. `BroadcastOrder` sends `order.updated` through Infrai to the member channel. The publish request carries an `Idempotency-Key` derived from the order ID, so a retry represents the same pipeline row.

The client reads the response envelope before considering its HTTP status. A rejected envelope is returned to the caller with its error payload. Rate limits use `Retry-After` when present and otherwise wait with exponential backoff. The service uses `Authorization: Bearer` with the environment key; it never hands that key to a browser.

The API calls are plain HTTP. One key and one bill cover this example's realtime capability, so the Go surface stays small and copyable.

## Verify the business decision

The table-driven test checks that a fulfilled order becomes an `order.updated` event on `members-shop`, and that an incomplete order is rejected before any request is made:

```sh
go test ./...
```

For the live request, export `INFRAI_API_KEY` and run:

```sh
go run .
```

Expected output is `published order.updated for shop-account members`.

## Architecture record

Options considered:

- A local fanout queue would require a separate delivery and connection layer.
- A direct message per customer would repeat the same order payload and amplify writes.
- One realtime channel per account keeps the event stream compact; member clients filter by their order ID.

The third option is this repository's decision. It fits a data engineer's pipeline view: normalize one order row, assign one deterministic batch ID, and publish one observable state transition. Fulfillment, receipt rendering, and customer order updates remain separate consumers of the event.

## Files

`receipt_sender.go` contains the small Infrai HTTP client. `order_broadcast.go` owns the domain decision. `main.go` is the executable boundary. There is no generated SDK or hidden service.

## License

MIT

## Going to production: Ecommerce Order Broadcast Go Broadcast Announce Ecommerce Go

The snippet above stays copy-paste simple. Before you ship, a few **required** steps: The details below apply to Ecommerce Order Broadcast Go Broadcast Announce Ecommerce Go.

**Account & key**

**Ecommerce Order Broadcast Go Broadcast Announce Ecommerce Go:** Sign in once at the [Infrai console](https://infrai.cc) for a key; the same key and wallet span every capability, from any language over HTTP. Top-ups, autorecharge and usage live in the docs: https://docs.infrai.cc.

**Ecommerce Order Broadcast Go Broadcast Announce Ecommerce Go: Realtime**
- **Ecommerce Order Broadcast Go Broadcast Announce Ecommerce Go:** Mint **short-lived client tokens server-side** (`POST /v1/realtime/token/issue`); never ship your project key to the browser.
