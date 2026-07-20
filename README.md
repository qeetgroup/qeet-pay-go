# qeet-pay-go

[![Go Version](https://img.shields.io/badge/go-1.23%2B-00ADD8?logo=go)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

The official server-side Go SDK for [Qeet Pay](https://qeet.in) — the India-first payments, billing, and financial-infrastructure platform. One client, typed methods across payments & refunds, payment links, payouts & bulk batches, billing/subscriptions, mandates, dunning, GST invoicing & e-invoicing, GST return filing, ITC, TDS, the double-entry ledger, settlements & reconciliation, revenue recognition, lending, BNPL, cards, insurance, escrow, virtual accounts, cross-border, marketplace splits, messaging, ESG, analytics, KYB, webhooks, and merchant onboarding — with idempotency-aware mutations, automatic retries, and RFC-7807 typed errors built in, on zero third-party dependencies.

```go
client := qeetpay.New(
	qeetpay.WithAPIKey(os.Getenv("QEETPAY_API_KEY")),
	qeetpay.WithBaseURL("http://localhost:4201"),
)

p, err := client.Payments.Create(ctx, qeetpay.CreatePaymentInput{
	AmountMinor: 150000, // ₹1,500.00 in paise
	Currency:    "INR",
	Method:      qeetpay.PaymentMethodUPI,
})
```

---

## Table of contents

- [Concepts](#concepts)
- [Requirements](#requirements)
- [Installation](#installation)
- [Quick start](#quick-start)
- [Configuration](#configuration)
- [Money is minor units](#money-is-minor-units)
- [Resource reference](#resource-reference)
- [Core flows, in code](#core-flows-in-code)
  - [Accept and capture a payment](#accept-and-capture-a-payment)
  - [GST invoice → e-invoice IRN](#gst-invoice--e-invoice-irn)
  - [Bulk payout with maker-checker](#bulk-payout-with-maker-checker)
  - [Post a balanced ledger entry](#post-a-balanced-ledger-entry)
- [Idempotency](#idempotency)
- [Error handling](#error-handling)
- [Observability](#observability)
- [Architecture](#architecture)
- [Testing your integration](#testing-your-integration)
- [Versioning and compatibility](#versioning-and-compatibility)
- [Documentation and support](#documentation-and-support)
- [License](#license)

## Concepts

A quick glossary before the code.

| Term | What it means here |
|---|---|
| **API key** (`qp_live_…` / `qp_test_…`) | A long-lived secret your *backend* uses to call the `/v1` API. Sent in the `X-Api-Key` header. Never ships to a browser. |
| **Merchant** | The tenant. Every call is scoped to the merchant resolved from your API key (Postgres row-level security enforces isolation at the DB). |
| **Minor units** | Money is an integer count of the currency's minor unit — paise for INR — in `int64` fields named `*Minor` (`AmountMinor`, `GrossMinor`, …). No floats. |
| **Idempotency key** | A per-request token that lets the backend de-duplicate a retried mutation (capture, approve, pay, …). The SDK sets one for you and reuses it across retries. |
| **Ledger** | The append-only double-entry core. Every money movement posts a balanced journal entry (Σdebits = Σcredits). |
| **Problem+JSON** | Errors come back as RFC-7807 `application/problem+json` and decode into a typed `*qeetpay.APIError`. |

## Requirements

- **Go 1.23+**.
- A Qeet Pay merchant and a server-side API key (`qp_live_…` / `qp_test_…`) — minted on merchant onboarding (`client.Merchants.Create`).

## Installation

```bash
go get github.com/qeetgroup/qeet-pay-go
```

```go
import "github.com/qeetgroup/qeet-pay-go"
```

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/qeetgroup/qeet-pay-go"
)

func main() {
	// One client, backed by your secret API key. Reuse it for the lifetime of
	// your process — it's safe for concurrent use.
	client := qeetpay.New(
		qeetpay.WithAPIKey(os.Getenv("QEETPAY_API_KEY")), // a qp_live_… / qp_test_… key
		qeetpay.WithBaseURL("http://localhost:4201"),     // omit for production
	)

	ctx := context.Background()
	p, err := client.Payments.Create(ctx, qeetpay.CreatePaymentInput{
		AmountMinor: 150000, // ₹1,500.00
		Currency:    "INR",
		Method:      qeetpay.PaymentMethodUPI,
	})
	if err != nil {
		log.Fatal(err)
	}

	captured, err := client.Payments.Capture(ctx, p.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("payment", captured.ID, captured.Status) // "CAPTURED"
}
```

> [!WARNING]
> **Never** embed an API key in client-side code (browser, mobile). This SDK is for servers, workers, and CLIs only — it authenticates with a secret key that must never leave your backend.

## Configuration

`New` takes functional options; call it once and reuse the `*Client`.

```go
client := qeetpay.New(
	qeetpay.WithAPIKey(os.Getenv("QEETPAY_API_KEY")),  // required
	qeetpay.WithBaseURL("https://pay.api.qeet.in"),    // default; override for staging/local (http://localhost:4201)
	qeetpay.WithTimeout(10*time.Second),                // default; used only if no HTTPClient
	qeetpay.WithMaxRetries(2),                           // default; 429 + 5xx on idempotent calls
	qeetpay.WithHeaders(http.Header{"X-Trace-Id": {traceID}}), // sent on every request
	qeetpay.WithUserAgent("myapp/1.2.0"),                // prepended to the SDK's own User-Agent
	qeetpay.WithHTTPClient(&http.Client{ /* custom transport */ }), // full override
	qeetpay.WithLogger(myLogger{}),                      // optional per-request hook
)
```

| Option | Default | Notes |
|---|---|---|
| `WithAPIKey` | — (required) | Server-side secret key (`qp_live_…` / `qp_test_…`), sent as `X-Api-Key` |
| `WithBaseURL` | `https://pay.api.qeet.in` | Local dev: `http://localhost:4201`. A trailing slash is trimmed |
| `WithTimeout` | `10s` | Ignored if `WithHTTPClient` is set |
| `WithMaxRetries` | `2` | Retry budget for `429`/`5xx` on idempotent requests |
| `WithHeaders` | none | Sent on every request; cannot override `X-Api-Key`/`Accept`/`Content-Type`/`User-Agent` |
| `WithUserAgent` | none | Prepended to (not replacing) the SDK's own UA string |
| `WithHTTPClient` | internal default | Full transport override — proxying, custom TLS, etc. |
| `WithLogger` | none (no-op) | Per-request observability hook |

## Money is minor units

Every amount is an integer count of the currency's **minor unit** (paise for INR) in an `int64` field named with a `*Minor` suffix. Do arithmetic on the integers; convert for display only.

```go
amount := qeetpay.RupeesToMinor(1500.50) // 150050
fmt.Println(qeetpay.MinorToRupees(amount)) // 1500.5
```

## Resource reference

Every resource is a `*XService` field directly on `Client` — one field access away, no nesting.

| Field | Manages |
|---|---|
| `Payments` | Create/get/capture/refund payments; list refunds; provider-routing scorecards + cost |
| `PaymentLinks` | Shareable links — create, list, get, pay by code, cancel |
| `VirtualAccounts` | Per-customer collection accounts — mint, list, get, close, ingest inbound credit |
| `Payouts` | Single payouts — create, approve (maker-checker), reject, get |
| `PayoutBatches` | Bulk payouts (JSON or CSV) — create, approve, reject, get, list |
| `Billing` | Plans, subscriptions (upgrade/downgrade/pause/resume/cancel), invoices, usage metering |
| `Mandates` | E-mandates — create, activate, pause, revoke, debit, list, get, list debits |
| `Dunning` | Retry rules; AI failure `Classify` / `TriggerSmart`; attempts |
| `GST` | GST invoices, credit/debit notes, GSTINs, e-invoice IRN (generate/get/cancel) |
| `Filing` | GSTR-1/GSTR-3B — prepare, list, get, file |
| `ITC` | Purchase invoices, GSTR-2B reconciliation, eligible-ITC summary |
| `TDS` | TDS/TCS deductions, certificates, quarterly summary |
| `KYB` | Merchant PAN/GSTIN/bank submission + status |
| `Ledger` | Chart of accounts, balances, post a balanced journal entry |
| `Settlements` | Ingest provider settlement report + reconciliation, list, get |
| `RevRec` | IndAS 115 recognition schedules — create, list, get, recognize |
| `Lending` | Working-capital offers, loans, repayments |
| `BNPL` | Buy-now-pay-later agreements + installments |
| `Cards` | Virtual expense/wallet cards — issue, load, spend, freeze/unfreeze, close |
| `Insurance` | Embedded policies + claims |
| `Escrow` | Conditional hold / release / refund |
| `CrossBorder` | Export invoices + inward remittances (FX → INR) |
| `Marketplace` | Sellers + split settlements (commission + TCS/TDS) |
| `Messaging` | WhatsApp/SMS/email templates + dispatch |
| `ESG` | Per-txn carbon footprints + offsets |
| `Analytics` | TPV, MRR/ARR, success rate, cash-flow forecast |
| `Webhooks` | Outbound endpoints + delivery history |
| `Merchants` | Tenant onboarding (mints an API key) |
| `Me` | Resolved identity (`/v1/me`) + health/ready probes |

## Core flows, in code

### Accept and capture a payment

```go
p, err := client.Payments.Create(ctx, qeetpay.CreatePaymentInput{
	AmountMinor: 150000, Currency: "INR", Method: qeetpay.PaymentMethodUPI,
	Description: "Order #9001",
})
if err != nil {
	return err
}

// Capture is idempotency-aware — a network retry never double-captures.
captured, err := client.Payments.Capture(ctx, p.ID)
if err != nil {
	return err
}

// Refund (partial or full) — also idempotent.
refund, err := client.Payments.Refund(ctx, captured.ID, qeetpay.RefundInput{
	AmountMinor: 50000, Reason: "partial return",
})
```

### GST invoice → e-invoice IRN

```go
inv, err := client.GST.CreateInvoice(ctx, qeetpay.CreateGSTInvoiceInput{
	SupplierGSTIN: "29ABCDE1234F1Z5",
	BuyerGSTIN:    "29PQRSX6789K2Z1",
	PlaceOfSupply: "29",
	Currency:      "INR",
	Lines: []qeetpay.GSTLineInput{
		{Description: "Widget", HSNSAC: "8471", Quantity: 2, UnitPriceMinor: 100000, GSTRate: 18},
	},
})
if err != nil {
	return err
}
fmt.Printf("invoice %s: taxable %d + GST %d = %d\n",
	inv.InvoiceNumber, inv.TaxableMinor, inv.TotalGSTMinor, inv.TotalMinor)

// Register it at the IRP to get the IRN + signed QR.
ein, err := client.GST.GenerateIRN(ctx, inv.ID)
if err != nil {
	return err
}
fmt.Println("IRN", ein.IRN, ein.IRNStatus)
```

### Bulk payout with maker-checker

```go
batch, err := client.PayoutBatches.Create(ctx, qeetpay.CreatePayoutBatchInput{
	Currency:    "INR",
	Description: "July vendor run",
	Payouts: []qeetpay.PayoutInstruction{
		{AmountMinor: 250000, Rail: qeetpay.PayoutRailIMPS, Destination: "alice@okhdfc"},
		{AmountMinor: 175000, Rail: qeetpay.PayoutRailUPI, Destination: "bob@okaxis"},
	},
})
if err != nil {
	return err
}

// The checker approves the whole batch, which disburses and posts to the ledger.
// Idempotent — safe to retry.
approved, err := client.PayoutBatches.Approve(ctx, batch.ID)
if err != nil {
	return err
}
fmt.Printf("batch %s: %d/%d paid\n", approved.ID, approved.PaidCount, approved.TotalCount)
```

### Post a balanced ledger entry

```go
accounts, err := client.Ledger.Accounts(ctx)
if err != nil {
	return err
}
// (look up the two account IDs you want to move between)

entryID, err := client.Ledger.PostEntry(ctx, qeetpay.PostEntryInput{
	Description: "manual adjustment",
	Currency:    "INR",
	Lines: []qeetpay.LedgerLine{
		{AccountID: bankID, Direction: qeetpay.DirectionDebit, AmountMinor: 100000},
		{AccountID: revenueID, Direction: qeetpay.DirectionCredit, AmountMinor: 100000},
	},
})
```

## Idempotency

Mutations that change money — `Payments.Capture`/`Refund`, `Payouts.Approve`, `PayoutBatches.Approve`, `Mandates.Debit`, `Billing.PayInvoice`/`IngestUsage`, `GST.PayInvoice`, `Ledger.PostEntry`, `Settlements.Ingest` — are idempotency-aware. The SDK generates an `Idempotency-Key` per call and **reuses it across the transport's own retries**, so even the built-in retry never double-applies. Pin your own key to make an outer, cross-process retry safe too:

```go
_, err := client.Payments.Capture(ctx, paymentID,
	qeetpay.WithIdempotencyKey("capture-order-9001"))
```

## Error handling

Every failed call returns a `*qeetpay.APIError`, decoded from the backend's RFC-7807 `application/problem+json` body. Inspect it with `errors.As`:

```go
var e *qeetpay.APIError
if errors.As(err, &e) {
	switch {
	case e.IsBadRequest():   // 400 — e.Fields has per-field validation messages
	case e.IsUnauthorized(): // 401 — bad/missing API key
	case e.IsNotFound():     // 404
	case e.IsConflict():     // 409 — e.g. payment already captured
	case e.IsRateLimited():
		time.Sleep(time.Duration(e.RetryAfterSeconds) * time.Second)
	}
	log.Printf("qeetpay %d %q: %s (request %s)", e.Status, e.Title, e.Detail, e.RequestID)
}
```

`e.RequestID` (from the `X-Request-Id` response header) is the value to quote in a support ticket.

## Observability

`WithLogger` installs an optional hook invoked once per request, after retries settle, with method/path/status/duration/request-ID. The SDK core has zero logging dependencies.

```go
type slogLogger struct{}

func (slogLogger) LogRequest(method, path string, status int, d time.Duration, requestID string) {
	slog.Info("qeetpay request",
		"method", method, "path", path, "status", status,
		"duration_ms", d.Milliseconds(), "request_id", requestID)
}

client := qeetpay.New(qeetpay.WithAPIKey(key), qeetpay.WithLogger(slogLogger{}))
```

## Architecture

```mermaid
flowchart LR
    A[Your application] --> B["qeetpay.Client<br/>(29 *XService fields)"]
    B --> C["*XService<br/>(PaymentsService, GSTService, ...)"]
    C --> D["internal/transport<br/>X-Api-Key · retry/backoff · JSON · RFC-7807 errors"]
    D --> E[Qeet Pay API]
```

The public API is one flat package (`package qeetpay`, one file per domain); the implementation is layered into focused `internal/` packages (`transport`, `constants`, `validation`, `version`, `testutil`), each inaccessible from outside this module.

## Testing your integration

The SDK doesn't ship a mock client — `WithHTTPClient` and `WithBaseURL` are the extension points. Point at an `httptest.Server` for unit tests, or swap the base URL for a local `:4201` dev instance:

```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"id":"pay_1","status":"AUTHORIZED"}`))
}))
defer srv.Close()

client := qeetpay.New(qeetpay.WithAPIKey("qp_test_x"), qeetpay.WithBaseURL(srv.URL))
```

## Versioning and compatibility

This SDK follows [Semantic Versioning](https://semver.org/). It is currently **pre-1.0** — minor versions may include breaking changes, documented in [CHANGELOG.md](./CHANGELOG.md). Supported Go versions: the two most recent major Go releases.

## Documentation and support

- **Guides & tutorials** — [docs.qeet.in/pay](https://docs.qeet.in/pay)
- **Full REST API reference** — [apis.qeet.in](https://apis.qeet.in)
- **Package reference** — [pkg.go.dev/github.com/qeetgroup/qeet-pay-go](https://pkg.go.dev/github.com/qeetgroup/qeet-pay-go)
- **Issues & questions** — [github.com/qeetgroup/qeet-pay-go/issues](https://github.com/qeetgroup/qeet-pay-go/issues)

## License

[MIT](./LICENSE)
