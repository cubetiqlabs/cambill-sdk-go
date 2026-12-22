# cambill-sdk-go

Go server SDK for **CamBill**. Guide: [docs.cambill.cubis.tech/docs/sdk-go](https://docs.cambill.cubis.tech/docs/sdk-go).

Built for **Go 1.27** with **zero external runtime dependencies** — relying exclusively on the Go standard library for minimal supply-chain surface, strict security defaults, and high-throughput HTTP/2 performance.

## Highlights

- **Zero External Dependencies**: Pure Go 1.27 standard library (`net/http`, `crypto/hmac`, `crypto/sha256`, `crypto/rand`, `crypto/tls`, `encoding/json`).
- **Complete Resource Coverage**:
  - `PaymentIntents` (`Create`, `Retrieve`, `Status`)
  - `Customers` (`Create`, `Retrieve`, `List`, `Update`, `Delete`, `CreatePortalToken`, `RevokePortalToken`)
  - `Products` (`Create`, `Retrieve`, `List`, `Update`)
  - `Prices` (`Create`, `Retrieve`, `List`, `Update`)
  - `Coupons` (`Create`, `Retrieve`, `List`, `Update`, `Redemptions`)
  - `TaxRates` (`Create`, `Retrieve`, `List`, `Update`, `Delete`)
  - `Invoices` (`Create`, `Retrieve`, `Update`, `Delete`, `Finalize`, `ApplyCoupon`, `Void`, `Duplicate`, `Events`)
  - `Subscriptions` (`Create`, `Retrieve`, `List`, `Update`, `Pause`, `Resume`, `Advance`, `Cancel`, `PreviewUpgrade`, `Upgrade`)
- **Open data**: `GetOpenData` and `ListOpenDataDays` (no API key required).
- **KHQR Helpers**: `KHQRImageURL` and `RenderKHQR` (SVG and PNG, no API key required).
- **Webhooks**: `SignWebhook`, `VerifyWebhook` (constant-time HMAC-SHA256 with multi-`v1` rotation support and 300s replay protection), `ConstructEvent`, `DecodeEventData[T]`, and `VerifyHTTPRequest`.
- **Resilience & Idempotency**:
  - Automatic RFC 4122 UUID v4 `Idempotency-Key` generated once before retries on every `POST` (overridable via `WithIdempotencyKey`).
  - Automatic retries (default `2`) on HTTP `429`, `5xx`, and network failures with `Retry-After` support and jittered exponential backoff capped at 30s.
- **Hardened Security**:
  - Validates API key prefix (`khpay_test_` / `khpay_live_`) and base URL format (rejects embedded credentials and non-HTTP(S) schemes).
  - Enforces TLS 1.2+ and **rejects all HTTP redirects** (`redirect: "error"` semantics) to prevent API key leakage and SSRF.
  - Rejects path-traversal and control characters in resource IDs before issuing requests.
  - Caps response body (`10 MiB`) and webhook body (`1 MiB`) reads to prevent memory exhaustion DoS.

## Installation

```bash
go get github.com/cubetiqlabs/cambill-sdk-go
```

After extracting locally, verify with the race detector:

```bash
go test -race -v ./...
```

## Quickstart

```go
package main

import (
	"context"
	"fmt"
	"log"

	cambill "github.com/cubetiqlabs/cambill-sdk-go"
)

func main() {
	ctx := context.Background()

	client, err := cambill.New("khpay_test_your_key") // or cambill.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	pi, err := client.PaymentIntents.Create(ctx, cambill.PaymentIntentInput{
		Amount:   1250, // $12.50 in USD cents
		Currency: cambill.CurrencyUSD,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("PaymentIntent %s -> %s\n", pi.ID, pi.PaymentLink)
}
```

## License

MIT
