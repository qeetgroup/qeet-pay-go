# Changelog

All notable changes to the Qeet Pay Go SDK are documented here. The format
follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the
project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] — 2026-07-16

Initial release.

### Added

**Client**

- `qeetpay.New(qeetpay.WithAPIKey("qp_live_…"), qeetpay.WithBaseURL("http://localhost:4201"), …)`
  — one client, every resource a `*XService` field directly on `Client` (no
  nesting; comment-banner grouped in `client.go`).
- Functional options: `WithAPIKey`, `WithBaseURL`, `WithHTTPClient`,
  `WithTimeout`, `WithMaxRetries`, `WithHeaders`, `WithUserAgent`, `WithLogger`.
- Authenticates with the `X-Api-Key` header (a `qp_live_…` / `qp_test_…`
  secret); default base URL `https://pay.api.qeet.in`.
- Zero third-party dependencies — standard library only.

**Money**

- Money is integer minor units (paise for INR) everywhere, carried in `int64`
  fields named with a `*Minor` suffix. `RupeesToMinor` / `MinorToRupees` convert
  for display only.

**Resources** — a typed service on `Client` for every Qeet Pay `/v1` domain:

- **Acceptance** — `Payments` (create, get, capture, refund, list refunds, plus
  provider-routing scorecards / cost), `PaymentLinks` (create, list, get, pay by
  code, cancel), `VirtualAccounts` (mint, list, get, close, ingest inbound
  credit).
- **Disbursement** — `Payouts` (create, approve, reject, get; maker-checker),
  `PayoutBatches` (create from JSON or CSV, approve, reject, get, list).
- **Recurring & collections** — `Billing` (plans, subscriptions with
  upgrade/downgrade/pause/resume/cancel, invoices, usage metering), `Mandates`
  (create, activate, pause, revoke, debit, list, get, list debits), `Dunning`
  (rules, `Classify`, `TriggerSmart`, attempts).
- **Tax & compliance** — `GST` (invoices, credit/debit notes, GSTINs, e-invoice
  IRN generate/get/cancel), `Filing` (GSTR-1/3B prepare, list, get, file),
  `ITC` (record purchases, reconcile against GSTR-2B, eligible summary), `TDS`
  (deductions, certificate, quarterly summary), `KYB` (PAN/GSTIN/bank, status).
- **Money core** — `Ledger` (accounts, balance, post balanced entry),
  `Settlements` (ingest report + reconciliation, list, get), `RevRec`
  (schedules, recognize).
- **Financial products** — `Lending` (offers, loans, repayments), `BNPL`
  (agreements, installments), `Cards` (issue, load, spend, freeze/unfreeze,
  close), `Insurance` (policies, claims), `Escrow` (hold, release, refund).
- **Platform & growth** — `CrossBorder` (export invoices + inward remittances),
  `Marketplace` (sellers + split settlements), `Messaging` (templates +
  dispatch), `ESG` (footprints + offsets).
- **Operations** — `Analytics` (TPV, MRR, ARR, success rate, cash-flow
  forecast), `Webhooks` (endpoints + deliveries), `Merchants` (onboarding),
  `Me` (resolved identity + health/ready probes).

**Cross-cutting**

- Idempotency-aware mutations: `Capture`, `Refund`, `Payouts.Approve`,
  `PayoutBatches.Approve`, `Mandates.Debit`, `Billing.PayInvoice`,
  `Billing.IngestUsage`, `GST.PayInvoice`, `Ledger.PostEntry`,
  `Settlements.Ingest` take `qeetpay.WithIdempotencyKey`; the SDK auto-generates
  and reuses a key across its own retries so a mutation never double-applies.
- Automatic retry with exponential backoff + jitter on `429`/`5xx` (idempotent
  requests only for `5xx`).
- Typed `*qeetpay.APIError` decoded from the backend's RFC-7807
  `application/problem+json` body — `Status`/`Title`/`Detail`/`Type`/`Instance`/
  `Fields`/`RequestID`/`RetryAfterSeconds` with `Is*` predicate helpers.
- Optional per-request `Logger` observability hook — no logging dependency baked
  into the core.

### Notes

Every resource, path, and field shape in this release was verified directly
against the Qeet Pay backend's Spring `@RestController` route tables and record
DTOs (Jackson camelCase JSON), not assumed from a spec. Money fields are integer
minor units (paise), matching the backend's `amount_minor` BIGINT convention.

[0.1.0]: https://github.com/qeetgroup/qeet-pay-go/releases/tag/v0.1.0
