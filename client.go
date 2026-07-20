// Package qeetpay is the server-side Go SDK for Qeet Pay: accept payments and
// refunds, disburse payouts, run billing/subscriptions, manage mandates and
// dunning, issue GST invoices and e-invoices, file GST returns, and drive every
// other resource of the India-first payments platform — ledger, settlements,
// reconciliation, revenue recognition, lending, BNPL, cards, insurance, escrow,
// virtual accounts, cross-border, marketplace splits, messaging, ESG, analytics,
// KYB, and webhooks.
//
// Authenticate with a secret API key (`qp_live_…` / `qp_test_…`); never embed
// it in client code. The package has no third-party dependencies — only the
// standard library.
//
//	client := qeetpay.New(
//		qeetpay.WithAPIKey(os.Getenv("QEETPAY_API_KEY")),
//		qeetpay.WithBaseURL("http://localhost:4201"),
//	)
//	p, err := client.Payments.Create(ctx, qeetpay.CreatePaymentInput{
//		AmountMinor: 150000, // ₹1,500.00 in paise
//		Currency:    "INR",
//		Method:      qeetpay.PaymentMethodUPI,
//	})
//
// Money is always integer minor units (paise for INR) in int64 fields named
// *Minor. Every resource sits directly on Client as a *XService field —
// comment banners below group them for documentation only; there is no nesting,
// so every resource is one field access away: client.Payments, client.GST,
// client.Ledger.
package qeetpay

import "github.com/qeetgroup/qeet-pay-go/internal/transport"

// Client is the Qeet Pay API client. Construct once with New and reuse it; it
// is safe for concurrent use.
type Client struct {
	// Acceptance — taking money in.
	Payments        *PaymentsService        // payments, refunds, provider routing/scorecards
	PaymentLinks    *PaymentLinksService    // shareable pay-by-link
	VirtualAccounts *VirtualAccountsService // per-customer collection accounts

	// Disbursement — paying money out.
	Payouts       *PayoutsService       // single payouts (maker-checker)
	PayoutBatches *PayoutBatchesService // bulk payouts (JSON or CSV)

	// Recurring & collections.
	Billing  *BillingService  // plans, subscriptions, invoices, usage metering
	Mandates *MandatesService // e-mandates + recurring debits
	Dunning  *DunningService  // retry rules, AI failure classification

	// Tax & compliance (India).
	GST    *GSTService    // GST invoices, credit/debit notes, GSTINs, e-invoice IRN, AI classify + rate-change impact
	Filing *FilingService // GSTR-1/GSTR-3B return preparation + filing
	ITC    *ITCService    // input tax credit + GSTR-2B reconciliation
	TDS    *TDSService    // TDS/TCS deductions + certificates + quarterly returns
	KYB    *KYBService    // merchant PAN/GSTIN/bank verification + V-CIP + UBO
	KYC    *KYCService    // end-customer KYC (consent, PAN, Aadhaar e-KYC)
	AML    *AMLService    // screening, mule-scan, monitoring, cases, STR/FIU

	// Money core.
	Ledger      *LedgerService      // double-entry accounts + journal entries
	Settlements *SettlementsService // provider settlements + reconciliation
	RevRec      *RevRecService      // IndAS 115 revenue recognition
	Treasury    *TreasuryService    // cash sweeps + idle-cash recommendation
	Accounting  *AccountingService  // Tally/Zoho/SAP sync connections + exports

	// Financial products.
	Lending   *LendingService   // working-capital advances
	BNPL      *BNPLService      // buy-now-pay-later installments
	Cards     *CardsService     // virtual expense/wallet cards
	Insurance *InsuranceService // embedded protection cover
	Escrow    *EscrowService    // conditional hold/release/refund
	Payroll   *PayrollService   // salary batches + statutory deductions + slips

	// Platform & growth.
	CrossBorder *CrossBorderService // export invoices + inward FX + outbound LRS remittances
	Marketplace *MarketplaceService // sellers + split settlements
	ONDC        *ONDCService        // ONDC order settlement + party splits
	Offline     *OfflineService     // UPI Lite, POS, Bharat QR, UPI 123Pay
	Messaging   *MessagingService   // WhatsApp/SMS/email templates + dispatch + WhatsApp pay/inbound
	ESG         *ESGService         // per-txn carbon footprint + offsets

	// AI & agents.
	AI      *AIService      // AI gateway health + decision audit log
	Agentic *AgenticService // scoped agent mandates + MCP tool manifest
	Copilot *CopilotService // natural-language query over merchant data
	Fraud   *FraudService   // fraud-scoring decision log

	// Operations.
	Analytics *AnalyticsService // TPV, MRR/ARR, success rate, cash-flow forecast, compliance health
	Webhooks  *WebhooksService  // outbound webhook endpoints + deliveries
	Merchants *MerchantsService // tenant onboarding
	Me        *MeService        // resolved identity + health probes

	transport *transport.Transport
}

// New builds a client from functional options. WithAPIKey is required; without
// it the first request fails as an authentication error.
//
//	client := qeetpay.New(
//		qeetpay.WithAPIKey("qp_live_…"),
//		qeetpay.WithBaseURL("http://localhost:4201"),
//	)
func New(opts ...Option) *Client {
	cfg := config{}
	for _, o := range opts {
		o(&cfg)
	}

	t := transport.New(transport.Options{
		APIKey:     cfg.apiKey,
		BaseURL:    cfg.baseURL,
		HTTPClient: cfg.httpClient,
		Timeout:    cfg.timeout,
		MaxRetries: cfg.maxRetries,
		Headers:    cfg.headers,
		UserAgent:  cfg.userAgent,
		Logger:     cfg.logger,
	})

	return &Client{
		transport: t,

		Payments:        &PaymentsService{t: t},
		PaymentLinks:    &PaymentLinksService{t: t},
		VirtualAccounts: &VirtualAccountsService{t: t},

		Payouts:       &PayoutsService{t: t},
		PayoutBatches: &PayoutBatchesService{t: t},

		Billing:  &BillingService{t: t},
		Mandates: &MandatesService{t: t},
		Dunning:  &DunningService{t: t},

		GST:    &GSTService{t: t},
		Filing: &FilingService{t: t},
		ITC:    &ITCService{t: t},
		TDS:    &TDSService{t: t},
		KYB:    &KYBService{t: t},
		KYC:    &KYCService{t: t},
		AML:    &AMLService{t: t},

		Ledger:      &LedgerService{t: t},
		Settlements: &SettlementsService{t: t},
		RevRec:      &RevRecService{t: t},
		Treasury:    &TreasuryService{t: t},
		Accounting:  &AccountingService{t: t},

		Lending:   &LendingService{t: t},
		BNPL:      &BNPLService{t: t},
		Cards:     &CardsService{t: t},
		Insurance: &InsuranceService{t: t},
		Escrow:    &EscrowService{t: t},
		Payroll:   &PayrollService{t: t},

		CrossBorder: &CrossBorderService{t: t},
		Marketplace: &MarketplaceService{t: t},
		ONDC:        &ONDCService{t: t},
		Offline:     &OfflineService{t: t},
		Messaging:   &MessagingService{t: t},
		ESG:         &ESGService{t: t},

		AI:      &AIService{t: t},
		Agentic: &AgenticService{t: t},
		Copilot: &CopilotService{t: t},
		Fraud:   &FraudService{t: t},

		Analytics: &AnalyticsService{t: t},
		Webhooks:  &WebhooksService{t: t},
		Merchants: &MerchantsService{t: t},
		Me:        &MeService{t: t},
	}
}
