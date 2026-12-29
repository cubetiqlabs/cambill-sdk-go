package cambill

import "encoding/json"

// Currency is an ISO-4217 currency code supported by CamBill.
// All monetary amounts are integers in the currency's minor unit (USD cents, KHR riel).
type Currency string

const (
	CurrencyUSD Currency = "USD"
	CurrencyKHR Currency = "KHR"
)

// Mode indicates whether a resource belongs to test or live mode.
type Mode string

const (
	ModeTest Mode = "test"
	ModeLive Mode = "live"
)

// Metadata attaches arbitrary string key-value pairs to CamBill resources.
type Metadata map[string]string

// ListParams holds standard pagination and search query parameters.
type ListParams struct {
	Page  int
	Limit int
	Q     string
}

// Page is the generic paginated response envelope returned by list endpoints.
type Page[T any] struct {
	Data  []T `json:"data"`
	Total int `json:"total"`
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

// --- Payment Intents ---

// PaymentIntentStatusValue represents the lifecycle state of a PaymentIntent.
type PaymentIntentStatusValue string

const (
	PaymentIntentRequiresPaymentMethod PaymentIntentStatusValue = "requires_payment_method"
	PaymentIntentSucceeded             PaymentIntentStatusValue = "succeeded"
	PaymentIntentExpired               PaymentIntentStatusValue = "expired"
)

// PaymentIntentInput configures POST /v1/payment-intents.
type PaymentIntentInput struct {
	Amount   int64    `json:"amount"` // minor units: 1050 is $10.50
	Currency Currency `json:"currency"`
	// ExternalID is your own reference, such as an order number: plain text, up
	// to 30 characters. Reusing an open or paid payment's returns that payment,
	// with Reused and Warning; reusing an expired one's is a 409 without Reissue.
	ExternalID string `json:"external_id,omitempty"`
	// Reissue creates a new payment when ExternalID belongs to an expired one.
	Reissue     bool   `json:"reissue,omitempty"`
	CustomerID  string `json:"customer_id,omitempty"` // your own id, up to 255 characters
	Description string `json:"description,omitempty"` // shown to the payer, up to 120 characters
	Metadata    string `json:"metadata,omitempty"`    // your own notes, up to 500 characters
	ExpiresIn   int    `json:"expires_in,omitempty"`  // 5..43200 minutes, default 1440
	QRMethod    string `json:"qr_method,omitempty"`   // "bakong_khqr", "abapay_khqr" or "aba_link": return this QR

	SuccessURL string `json:"success_url,omitempty"`
	CancelURL  string `json:"cancel_url,omitempty"`
}

// PaymentIntentStatus is returned by GET /v1/payment-intents/{id}/status.
type PaymentIntentStatus struct {
	ID     string                   `json:"id"`
	Status PaymentIntentStatusValue `json:"status"`
}

// PaymentIntent represents a CamBill payment intent resource.
type PaymentIntent struct {
	ID           string                   `json:"id"`
	Object       string                   `json:"object"`
	Mode         Mode                     `json:"mode"`
	Amount       int64                    `json:"amount"`
	Currency     Currency                 `json:"currency"`
	Status       PaymentIntentStatusValue `json:"status"`
	ExternalID   string                   `json:"external_id,omitempty"`
	CustomerID   string                   `json:"customer_id,omitempty"`
	Description  string                   `json:"description,omitempty"`
	Metadata     string                   `json:"metadata,omitempty"`
	BankProvider string                   `json:"bank_provider,omitempty"`
	BankTxID     string                   `json:"bank_tx_id,omitempty"`
	ReceiptNo    string                   `json:"receipt_no,omitempty"`
	ReceiptURL   string                   `json:"receipt_url,omitempty"`
	// ShortReceiptURL is a short address for ReceiptURL, when short links are on.
	ShortReceiptURL string  `json:"short_receipt_url,omitempty"`
	CampaignID      string  `json:"campaign_id,omitempty"`
	SuccessURL      string  `json:"success_url,omitempty"`
	CancelURL       string  `json:"cancel_url,omitempty"`
	ClientSecret    string  `json:"client_secret,omitempty"`
	PaymentLink     string  `json:"payment_link,omitempty"`
	Reused          bool    `json:"reused,omitempty"`  // on create: ExternalID was already used, nothing new was created
	Warning         string  `json:"warning,omitempty"` // on create, with Reused: what happened, for a person to read
	QRString        string  `json:"qr_string,omitempty"`
	QRMethod        string  `json:"qr_method,omitempty"`
	QRExpiresAt     string  `json:"qr_expires_at,omitempty"`
	QRError         string  `json:"qr_error,omitempty"`
	CreatedAt       string  `json:"created_at"`
	ExpiresAt       string  `json:"expires_at,omitempty"`
	SettledAt       *string `json:"settled_at"`
}

// --- Customers ---

// CustomerInput configures customer creation and updates.
type CustomerInput struct {
	ExternalID string   `json:"external_id,omitempty"`
	Name       string   `json:"name,omitempty"`
	Email      string   `json:"email,omitempty"`
	Phone      string   `json:"phone,omitempty"`
	TaxID      string   `json:"tax_id,omitempty"`
	Metadata   Metadata `json:"metadata,omitempty"`
}

// Customer represents a CamBill customer resource.
type Customer struct {
	ID         string   `json:"id"`
	Object     string   `json:"object"`
	Mode       Mode     `json:"mode"`
	ExternalID string   `json:"external_id,omitempty"`
	Name       string   `json:"name,omitempty"`
	Email      string   `json:"email,omitempty"`
	Phone      string   `json:"phone,omitempty"`
	TaxID      string   `json:"tax_id,omitempty"`
	Metadata   Metadata `json:"metadata,omitempty"`
	CreatedAt  string   `json:"created_at"`
	UpdatedAt  string   `json:"updated_at"`
}

// PortalToken is a customer's portal access. Token and Link are returned once,
// when it is created.
type PortalToken struct {
	Object     string  `json:"object"`
	Customer   string  `json:"customer"`
	Active     bool    `json:"active"`
	Prefix     string  `json:"prefix"`
	Token      string  `json:"token,omitempty"`
	Link       string  `json:"link,omitempty"`
	ShortLink  string  `json:"short_link,omitempty"` // a short address for Link, when short links are on; lapses after 7 days
	CreatedAt  *string `json:"created_at"`
	LastUsedAt *string `json:"last_used_at"`
	RevokedAt  *string `json:"revoked_at"`
}

// DeletedCustomer represents the payload for customer.deleted webhook events or deleted expanded references.
type DeletedCustomer struct {
	ID      string `json:"id"`
	Object  string `json:"object,omitempty"`
	Deleted bool   `json:"deleted"`
}

// CustomerListParams filters GET /v1/customers.
type CustomerListParams struct {
	ListParams
	ExternalID string
	Email      string
}

// --- Products & Prices ---

// ProductInput configures product creation and updates.
type ProductInput struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	ExternalID  string   `json:"external_id,omitempty"`
	Active      *bool    `json:"active,omitempty"`
	Metadata    Metadata `json:"metadata,omitempty"`
}

// ProductListParams filters GET /v1/products.
type ProductListParams struct {
	ListParams
	Active *bool
}

// Product represents a CamBill product resource.
type Product struct {
	ID          string   `json:"id"`
	Object      string   `json:"object"`
	Mode        Mode     `json:"mode"`
	Prices      []Price  `json:"prices,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	ExternalID  string   `json:"external_id,omitempty"`
	Active      bool     `json:"active"`
	Metadata    Metadata `json:"metadata,omitempty"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
}

// PriceType distinguishes one-time and recurring prices.
type PriceType string

const (
	PriceTypeOneTime   PriceType = "one_time"
	PriceTypeRecurring PriceType = "recurring"
)

// BillingInterval specifies recurring billing cadence.
type BillingInterval string

const (
	IntervalDay   BillingInterval = "day"
	IntervalWeek  BillingInterval = "week"
	IntervalMonth BillingInterval = "month"
	IntervalYear  BillingInterval = "year"
)

// RecurringInfo describes a recurring price schedule.
type RecurringInfo struct {
	Interval      BillingInterval `json:"interval"`
	IntervalCount int             `json:"interval_count"`
}

// PriceInput configures POST /v1/prices.
type PriceInput struct {
	Product       string          `json:"product"`
	Currency      Currency        `json:"currency"`
	UnitAmount    int64           `json:"unit_amount"`
	Type          PriceType       `json:"type,omitempty"`
	Interval      BillingInterval `json:"interval,omitempty"`
	IntervalCount int             `json:"interval_count,omitempty"`
	Nickname      string          `json:"nickname,omitempty"`
	Metadata      Metadata        `json:"metadata,omitempty"`
}

// PriceUpdate configures PUT /v1/prices/{id}.
type PriceUpdate struct {
	Active   *bool    `json:"active,omitempty"`
	Nickname string   `json:"nickname,omitempty"`
	Metadata Metadata `json:"metadata,omitempty"`
}

// PriceListParams filters GET /v1/prices.
type PriceListParams struct {
	ListParams
	Product string
	Type    PriceType
	Active  *bool
}

// Price represents a CamBill price resource.
type Price struct {
	ID         string         `json:"id"`
	Object     string         `json:"object"`
	Mode       Mode           `json:"mode"`
	Product    string         `json:"product"`
	Currency   Currency       `json:"currency"`
	UnitAmount int64          `json:"unit_amount"`
	Type       PriceType      `json:"type"`
	Recurring  *RecurringInfo `json:"recurring"`
	Nickname   string         `json:"nickname,omitempty"`
	Active     bool           `json:"active"`
	Metadata   Metadata       `json:"metadata,omitempty"`
	CreatedAt  string         `json:"created_at"`
}

// --- Coupons & Tax Rates ---

// CouponDuration defines how long a coupon discount applies.
type CouponDuration string

const (
	CouponDurationOnce      CouponDuration = "once"
	CouponDurationForever   CouponDuration = "forever"
	CouponDurationRepeating CouponDuration = "repeating"
)

// CouponInput configures POST /v1/coupons.
type CouponInput struct {
	Name           string         `json:"name"`
	Code           string         `json:"code,omitempty"`
	PercentBPS     int64          `json:"percent_bps,omitempty"`
	AmountOff      int64          `json:"amount_off,omitempty"`
	Currency       Currency       `json:"currency,omitempty"`
	Duration       CouponDuration `json:"duration,omitempty"`
	DurationMonths int            `json:"duration_months,omitempty"`
	MaxRedemptions int            `json:"max_redemptions,omitempty"`
	RedeemBy       string         `json:"redeem_by,omitempty"`
	MinSubtotal    int64          `json:"min_subtotal,omitempty"`
	Products       []string       `json:"products,omitempty"`
	MaxPerCustomer int            `json:"max_per_customer,omitempty"`
	FirstTimeOnly  bool           `json:"first_time_only,omitempty"`
	StartsAt       string         `json:"starts_at,omitempty"`
}

// CouponUpdate configures PUT /v1/coupons/{id}.
type CouponUpdate struct {
	Name           string   `json:"name,omitempty"`
	Active         *bool    `json:"active,omitempty"`
	Code           string   `json:"code,omitempty"`
	MinSubtotal    *int64   `json:"min_subtotal,omitempty"`
	Products       []string `json:"products,omitzero"` // nil leaves them; []string{} clears them
	MaxPerCustomer *int     `json:"max_per_customer,omitempty"`
	FirstTimeOnly  *bool    `json:"first_time_only,omitempty"`
	StartsAt       string   `json:"starts_at,omitempty"`
	ClearStartsAt  bool     `json:"clear_starts_at,omitempty"`
	MaxRedemptions *int     `json:"max_redemptions,omitempty"`
	RedeemBy       string   `json:"redeem_by,omitempty"`
	ClearRedeemBy  bool     `json:"clear_redeem_by,omitempty"`
}

// CouponListParams filters GET /v1/coupons.
type CouponListParams struct {
	ListParams
	Active *bool
}

// Coupon represents a CamBill coupon resource.
type Coupon struct {
	ID             string         `json:"id"`
	Object         string         `json:"object"`
	Mode           Mode           `json:"mode"`
	Name           string         `json:"name"`
	PercentBPS     int64          `json:"percent_bps"`
	AmountOff      int64          `json:"amount_off"`
	Currency       Currency       `json:"currency,omitempty"`
	Duration       CouponDuration `json:"duration"`
	DurationMonths int            `json:"duration_months"`
	MaxRedemptions int            `json:"max_redemptions"`
	TimesRedeemed  int            `json:"times_redeemed"`
	Active         bool           `json:"active"`
	RedeemBy       *string        `json:"redeem_by"`
	StartsAt       *string        `json:"starts_at"`
	Code           string         `json:"code,omitempty"`
	MinSubtotal    int64          `json:"min_subtotal"`
	Products       []string       `json:"products"`
	MaxPerCustomer int            `json:"max_per_customer"`
	FirstTimeOnly  bool           `json:"first_time_only"`
	CreatedAt      string         `json:"created_at"`
}

// CouponRedemption represents a single invoice redemption record for a coupon.
type CouponRedemption struct {
	Invoice      string        `json:"invoice"`
	Number       string        `json:"number"`
	Status       InvoiceStatus `json:"status"`
	CustomerName string        `json:"customer_name,omitempty"`
	Currency     Currency      `json:"currency"`
	Discount     int64         `json:"discount"` // minor units taken off
	Total        int64         `json:"total"`
	RedeemedAt   *string       `json:"redeemed_at"`
}

// TaxRateInput configures POST /v1/tax_rates.
type TaxRateInput struct {
	Name       string `json:"name"`
	PercentBPS int64  `json:"percent_bps"`
	Inclusive  bool   `json:"inclusive,omitempty"`
	IsDefault  bool   `json:"is_default,omitempty"`
}

// TaxRateUpdate configures PUT /v1/tax_rates/{id}.
type TaxRateUpdate struct {
	Name       string `json:"name,omitempty"`
	PercentBPS *int64 `json:"percent_bps,omitempty"`
	Inclusive  *bool  `json:"inclusive,omitempty"`
	Active     *bool  `json:"active,omitempty"`
	IsDefault  *bool  `json:"is_default,omitempty"`
}

// TaxRateListParams filters GET /v1/tax_rates.
type TaxRateListParams struct {
	ListParams
	Active *bool
}

// TaxRate represents a CamBill tax rate resource.
type TaxRate struct {
	ID         string `json:"id"`
	Object     string `json:"object"`
	Mode       Mode   `json:"mode"`
	Name       string `json:"name"`
	PercentBPS int64  `json:"percent_bps"`
	Inclusive  bool   `json:"inclusive"`
	Active     bool   `json:"active"`
	IsDefault  bool   `json:"is_default"`
	CreatedAt  string `json:"created_at"`
}

// --- Invoices ---

// InvoiceStatus represents the lifecycle state of an Invoice.
type InvoiceStatus string

const (
	InvoiceStatusDraft InvoiceStatus = "draft"
	InvoiceStatusOpen  InvoiceStatus = "open"
	InvoiceStatusPaid  InvoiceStatus = "paid"
	InvoiceStatusVoid  InvoiceStatus = "void"
)

// InvoiceLineInput defines a line item when creating or updating an invoice.
type InvoiceLineInput struct {
	Description string `json:"description,omitempty"`
	Quantity    int    `json:"quantity"`
	UnitAmount  *int64 `json:"unit_amount,omitempty"`
	Price       string `json:"price,omitempty"`
	// TaxRates: nil for the business's default rate, []string{} for none.
	TaxRates []string `json:"tax_rates,omitzero"`
}

// InvoiceInput configures POST /v1/invoices and PUT /v1/invoices/{id}.
type InvoiceInput struct {
	ExternalID         string             `json:"external_id,omitempty"`
	Customer           string             `json:"customer,omitempty"`
	CustomerExternalID string             `json:"customer_external_id,omitempty"`
	CustomerName       string             `json:"customer_name,omitempty"`
	CustomerEmail      string             `json:"customer_email,omitempty"`
	CustomerPhone      string             `json:"customer_phone,omitempty"`
	CustomerTaxID      string             `json:"customer_tax_id,omitempty"`
	Currency           Currency           `json:"currency"`
	Lines              []InvoiceLineInput `json:"lines"`
	Coupon             string             `json:"coupon,omitempty"`
	Discount           *InvoiceDiscount   `json:"discount,omitempty"`
	Memo               string             `json:"memo,omitempty"`
	DueInDays          int                `json:"due_in_days,omitempty"`
	// PaymentTerms is a built-in schedule: due_on_receipt, net_15, net_30, net_60,
	// deposit_50 or split_25_25_50. Send this or Terms, not both.
	PaymentTerms string `json:"payment_terms,omitempty"`
	// Terms are your own installments; BPS must add up to exactly 10000.
	Terms    []InvoiceTerm `json:"terms,omitempty"`
	Metadata Metadata      `json:"metadata,omitempty"`
}

// InvoiceTerm is one installment of a payment schedule.
type InvoiceTerm struct {
	Label string `json:"label"`
	// BPS is the share of the total in hundredths of a percent (2500 = 25%).
	BPS int64 `json:"bps"`
	// DueInDays counts from issue and never goes below the installment before.
	DueInDays int `json:"due_in_days,omitempty"`
}

// InvoiceInstallment is an InvoiceTerm as the API returns it, with its amount.
type InvoiceInstallment struct {
	InvoiceTerm
	Amount int64   `json:"amount"`
	DueAt  *string `json:"due_at"`
	Paid   bool    `json:"paid"`
}

// InvoiceRetrieveParams configures optional expansion on GET /v1/invoices/{id}.
type InvoiceRetrieveParams struct {
	Expand string // e.g. "customer"
}

// LineTax represents a tax line applied to an invoice line item.
type LineTax struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	PercentBPS int64  `json:"percent_bps"`
	Inclusive  bool   `json:"inclusive"`
	Amount     int64  `json:"amount"`
}

// TaxBreakdownItem summarizes total tax collected per tax rate on an invoice.
type TaxBreakdownItem struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	PercentBPS int64  `json:"percent_bps"`
	Inclusive  bool   `json:"inclusive"`
	Taxable    int64  `json:"taxable"`
	Amount     int64  `json:"amount"`
}

// InvoiceLine represents a computed line item on an Invoice.
type InvoiceLine struct {
	Description string         `json:"description"`
	Quantity    int            `json:"quantity"`
	UnitAmount  int64          `json:"unit_amount"`
	Amount      int64          `json:"amount"`
	PriceID     string         `json:"price_id,omitempty"`
	Proration   bool           `json:"proration,omitempty"`
	Recurring   *RecurringInfo `json:"recurring,omitempty"`
	Discount    int64          `json:"discount,omitempty"`
	Taxes       []LineTax      `json:"taxes,omitempty"`
}

// InvoiceCouponRef is a compact coupon reference attached to an Invoice.
type InvoiceCouponRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Code string `json:"code,omitempty"`
}

// Invoice represents a CamBill invoice resource.
type Invoice struct {
	ID            string        `json:"id"`
	Object        string        `json:"object"`
	Subscription  string        `json:"subscription,omitempty"`
	UpgradeOf     string        `json:"upgrade_of,omitempty"`
	PeriodStart   string        `json:"period_start,omitempty"`
	PeriodEnd     string        `json:"period_end,omitempty"`
	Mode          Mode          `json:"mode"`
	Number        string        `json:"number"`
	Status        InvoiceStatus `json:"status"`
	Currency      Currency      `json:"currency"`
	Subtotal      int64         `json:"subtotal"`
	DiscountTotal int64         `json:"discount_total"`
	TaxTotal      int64         `json:"tax_total"`
	Total         int64         `json:"total"`
	// AmountPaid is below Total while installments remain.
	AmountPaid int64 `json:"amount_paid"`
	AmountDue  int64 `json:"amount_due"`
	// Terms is the payment schedule; empty for one payment in full.
	Terms            []InvoiceInstallment `json:"terms"`
	TaxBreakdown     []TaxBreakdownItem   `json:"tax_breakdown"`
	Coupon           *InvoiceCouponRef    `json:"coupon"`
	Discount         *InvoiceDiscount     `json:"discount"`
	TaxID            string               `json:"tax_id,omitempty"`
	Lines            []InvoiceLine        `json:"lines"`
	Memo             string               `json:"memo,omitempty"`
	Metadata         Metadata             `json:"metadata,omitempty"`
	CustomerID       string               `json:"customer_id,omitempty"`
	Customer         json.RawMessage      `json:"customer,omitempty"`
	CustomerName     string               `json:"customer_name,omitempty"`
	CustomerEmail    string               `json:"customer_email,omitempty"`
	CustomerPhone    string               `json:"customer_phone,omitempty"`
	CustomerTaxID    string               `json:"customer_tax_id,omitempty"`
	ExternalID       string               `json:"external_id,omitempty"`
	HostedInvoiceURL string               `json:"hosted_invoice_url,omitempty"`
	// PreviewURL is a draft's read-only preview page (24 hours; gone once issued).
	PreviewURL string `json:"preview_url,omitempty"`
	// ShortURL and ShortPreviewURL are short addresses for HostedInvoiceURL and PreviewURL.
	ShortURL        string  `json:"short_url,omitempty"`
	ShortPreviewURL string  `json:"short_preview_url,omitempty"`
	PaymentIntentID string  `json:"payment_intent_id,omitempty"`
	Suspended       bool    `json:"suspended"`
	Reports         int     `json:"reports"`
	CreatedAt       string  `json:"created_at"`
	DueAt           *string `json:"due_at"`
	FinalizedAt     *string `json:"finalized_at"`
	PaidAt          *string `json:"paid_at"`
}

// ActivityEvent represents an audit/timeline entry from GET /v1/invoices/{id}/events.
type ActivityEvent struct {
	ID        string         `json:"id"`
	Source    string         `json:"source"` // "invoice" | "payment"
	Type      string         `json:"type"`
	ActorType string         `json:"actor_type,omitempty"`
	Details   map[string]any `json:"details,omitempty"`
	CreatedAt string         `json:"created_at"`
}

// --- Subscriptions ---

// SubscriptionStatus represents the lifecycle state of a Subscription.
type SubscriptionStatus string

const (
	SubscriptionStatusActive   SubscriptionStatus = "active"
	SubscriptionStatusPaused   SubscriptionStatus = "paused"
	SubscriptionStatusCanceled SubscriptionStatus = "canceled"
)

// SubscriptionItem binds a Price ID and quantity to a subscription.
type SubscriptionItem struct {
	Price    string `json:"price"`
	Quantity int    `json:"quantity"`
}

// SubscriptionProduct is the product behind a subscription item, with your own id for it.
type SubscriptionProduct struct {
	ID         string `json:"id"`
	ExternalID string `json:"external_id"`
	Name       string `json:"name"`
}

// SubscriptionItemDetails is an item of a Subscription. Everything past Quantity
// comes with Expand "items", and in webhooks.
type SubscriptionItemDetails struct {
	Price         string               `json:"price"`
	Quantity      int                  `json:"quantity"`
	UnitAmount    int64                `json:"unit_amount,omitempty"`
	Currency      Currency             `json:"currency,omitempty"`
	Interval      BillingInterval      `json:"interval,omitempty"`
	IntervalCount int                  `json:"interval_count,omitempty"`
	Nickname      string               `json:"nickname,omitempty"`
	Product       *SubscriptionProduct `json:"product,omitempty"`
}

// SubscriptionCustomerDetails says who a subscription is for, with your own id for them.
type SubscriptionCustomerDetails struct {
	ID         string `json:"id"`
	ExternalID string `json:"external_id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
}

// SubscriptionInput configures POST /v1/subscriptions and PUT /v1/subscriptions/{id}.
type SubscriptionInput struct {
	Customer           string             `json:"customer,omitempty"`
	CustomerExternalID string             `json:"customer_external_id,omitempty"`
	Items              []SubscriptionItem `json:"items,omitempty"`
	DaysUntilDue       *int               `json:"days_until_due,omitempty"` // nil: 14 on create, unchanged on update; 0: no due date
	AutoIssue          *bool              `json:"auto_issue,omitempty"`
	CancelAtPeriodEnd  *bool              `json:"cancel_at_period_end,omitempty"`
	StartDate          string             `json:"start_date,omitempty"` // RFC 3339, on create only
	Coupon             string             `json:"coupon,omitempty"`
	Metadata           Metadata           `json:"metadata,omitempty"`
}

// SubscriptionRetrieveParams configures expansion on GET /v1/subscriptions/{id}.
type SubscriptionRetrieveParams struct {
	Expand string // "customer" | "items" | "customer,items"
}

// SubscriptionListParams filters GET /v1/subscriptions.
type SubscriptionListParams struct {
	ListParams
	Customer           string
	CustomerExternalID string
	Product            string
	ProductExternalID  string
	Price              string
	Coupon             string
	Status             SubscriptionStatus
	Expand             string
}

// SubscriptionCancelParams configures POST /v1/subscriptions/{id}/cancel.
type SubscriptionCancelParams struct {
	AtPeriodEnd bool `json:"at_period_end,omitempty"`
}

// SubscriptionUpgradeInput configures upgrade preview and execution.
type SubscriptionUpgradeInput struct {
	Items         []SubscriptionItem `json:"items"`
	ProrationDate string             `json:"proration_date,omitempty"`
}

// SubscriptionInvoiceSummary is a compact invoice summary embedded in a Subscription.
type SubscriptionInvoiceSummary struct {
	ID     string        `json:"id"`
	Number string        `json:"number"`
	Status InvoiceStatus `json:"status"`
	Total  int64         `json:"total"`
}

// SubscriptionPendingUpdate describes an unapplied subscription upgrade awaiting payment.
type SubscriptionPendingUpdate struct {
	Items     []SubscriptionItem         `json:"items"`
	ExpiresAt string                     `json:"expires_at"`
	Invoice   SubscriptionInvoiceSummary `json:"invoice"`
}

// SubscriptionCouponRef describes a coupon applied to a subscription.
type SubscriptionCouponRef struct {
	ID             string         `json:"id"`
	Name           string         `json:"name"`
	Code           string         `json:"code,omitempty"`
	Duration       CouponDuration `json:"duration"`
	DurationMonths int            `json:"duration_months"`
}

// Subscription represents a CamBill subscription resource.
type Subscription struct {
	ID       string `json:"id"`
	Object   string `json:"object"`
	Mode     Mode   `json:"mode"`
	Customer string `json:"customer"`
	// CustomerDetails comes with Expand "customer", and in webhooks.
	CustomerDetails    *SubscriptionCustomerDetails `json:"customer_details,omitempty"`
	Coupon             *SubscriptionCouponRef       `json:"coupon"`
	Status             SubscriptionStatus           `json:"status"`
	Items              []SubscriptionItemDetails    `json:"items"`
	BilledItems        []SubscriptionItem           `json:"billed_items"`
	PendingUpdate      *SubscriptionPendingUpdate   `json:"pending_update"`
	Currency           Currency                     `json:"currency"`
	Interval           BillingInterval              `json:"interval"`
	IntervalCount      int                          `json:"interval_count"`
	CurrentPeriodStart *string                      `json:"current_period_start"`
	CurrentPeriodEnd   *string                      `json:"current_period_end"`
	NextInvoiceAt      *string                      `json:"next_invoice_at"`
	DaysUntilDue       int                          `json:"days_until_due"`
	AutoIssue          bool                         `json:"auto_issue"`
	CancelAtPeriodEnd  bool                         `json:"cancel_at_period_end"`
	LatestInvoice      *SubscriptionInvoiceSummary  `json:"latest_invoice"`
	PastDue            bool                         `json:"past_due"`
	LastError          string                       `json:"last_error,omitempty"`
	Metadata           Metadata                     `json:"metadata,omitempty"`
	CreatedAt          string                       `json:"created_at"`
	CanceledAt         *string                      `json:"canceled_at"`
	// PreviousAttributes is set in change events: the old value of each field that changed.
	PreviousAttributes map[string]any `json:"previous_attributes,omitempty"`
}

// SubscriptionUpgradePreview is returned by POST /v1/subscriptions/{id}/upgrade/preview.
type SubscriptionUpgradePreview struct {
	Currency      Currency           `json:"currency"`
	ProrationDate string             `json:"proration_date"`
	Lines         []InvoiceLine      `json:"lines"`
	TaxBreakdown  []TaxBreakdownItem `json:"tax_breakdown"`
	Items         []SubscriptionItem `json:"items"`
	Subtotal      int64              `json:"subtotal"`
	DiscountTotal int64              `json:"discount_total"`
	TaxTotal      int64              `json:"tax_total"`
	Total         int64              `json:"total"`
	PeriodStart   string             `json:"period_start"`
	PeriodEnd     string             `json:"period_end"`
}

// --- Webhook Events ---

// EventType enumerates CamBill webhook event types.
type EventType string

const (
	EventPaymentIntentSucceeded     EventType = "payment_intent.succeeded"
	EventPaymentIntentExpired       EventType = "payment_intent.expired"
	EventInvoiceFinalized           EventType = "invoice.finalized"
	EventInvoicePaid                EventType = "invoice.paid"
	EventInvoiceUpdated             EventType = "invoice.updated"
	EventInvoiceVoided              EventType = "invoice.voided"
	EventInvoiceInstallmentPaid     EventType = "invoice.installment_paid"
	EventInvoiceOverpaid            EventType = "invoice.overpaid"
	EventInvoicePaymentMismatch     EventType = "invoice.payment_mismatch"
	EventCustomerCreated            EventType = "customer.created"
	EventCustomerUpdated            EventType = "customer.updated"
	EventCustomerDeleted            EventType = "customer.deleted"
	EventSubscriptionCreated        EventType = "subscription.created"
	EventSubscriptionUpdated        EventType = "subscription.updated"
	EventSubscriptionPaused         EventType = "subscription.paused"
	EventSubscriptionResumed        EventType = "subscription.resumed"
	EventSubscriptionCanceled       EventType = "subscription.canceled"
	EventSubscriptionRenewed        EventType = "subscription.renewed"
	EventSubscriptionInvoiceCreated EventType = "subscription.invoice_created"
	EventSubscriptionPastDue        EventType = "subscription.past_due"
	EventSubscriptionUpgraded       EventType = "subscription.upgraded"
	EventSubscriptionUpgradeUnappl  EventType = "subscription.upgrade_unapplied"
	EventPing                       EventType = "ping"
)

// Event is the top-level CamBill webhook event envelope.
type Event struct {
	ID        string          `json:"id"`
	Type      EventType       `json:"type"`
	CreatedAt string          `json:"created_at"`
	Data      json.RawMessage `json:"data"`
}

// OverpaymentDetails describes an invoice overpayment in invoice.overpaid events.
type OverpaymentDetails struct {
	PaymentIntentID string   `json:"payment_intent_id"`
	Amount          int64    `json:"amount"`
	Currency        Currency `json:"currency"`
}

// InvoiceOverpaidData is the data payload for invoice.overpaid events.
type InvoiceOverpaidData struct {
	Invoice
	Overpayment OverpaymentDetails `json:"overpayment"`
}

// MismatchDetails is the payment an invoice.payment_mismatch event reports.
type MismatchDetails struct {
	PaymentIntentID string   `json:"payment_intent_id"`
	Amount          int64    `json:"amount"`
	Currency        Currency `json:"currency"`
}

// InvoicePaymentMismatchData is the data payload for invoice.payment_mismatch
// events: a payment the invoice could not take. Refund it.
type InvoicePaymentMismatchData struct {
	Invoice
	Mismatch MismatchDetails `json:"mismatch"`
}

// InstallmentDetails is the installment an invoice.installment_paid event reports.
type InstallmentDetails struct {
	PaymentIntentID string `json:"payment_intent_id"`
	Installment     int    `json:"installment"`
	Of              int    `json:"of"`
	Amount          int64  `json:"amount"`
	AmountPaid      int64  `json:"amount_paid"`
}

// InvoiceInstallmentPaidData is the data payload for invoice.installment_paid events.
type InvoiceInstallmentPaidData struct {
	Invoice
	Installment InstallmentDetails `json:"installment"`
}

// SubscriptionInvoiceCreatedData is the data payload for subscription.invoice_created events.
type SubscriptionInvoiceCreatedData struct {
	Subscription
	InvoiceID      string `json:"invoice"`
	PeriodStart    string `json:"period_start"`
	PeriodEnd      string `json:"period_end"`
	InvoiceDetails struct {
		ID            string        `json:"id"`
		Status        InvoiceStatus `json:"status"`
		Total         int64         `json:"total"`
		Currency      Currency      `json:"currency"`
		Subtotal      int64         `json:"subtotal"`
		DiscountTotal int64         `json:"discount_total"`
		TaxTotal      int64         `json:"tax_total"`
	} `json:"invoice_details"`
}

// SubscriptionPastDueData is the data payload for subscription.past_due events. The payer's
// link is never in a webhook: read HostedInvoiceURL with Invoices.Retrieve.
type SubscriptionPastDueData struct {
	Subscription
	PastDueInvoice struct {
		ID       string   `json:"id"`
		Number   string   `json:"number"`
		Total    int64    `json:"total"`
		Currency Currency `json:"currency"`
		DueAt    *string  `json:"due_at"`
	} `json:"past_due_invoice"`
}

// SubscriptionUpgradeData is the data payload for subscription.upgraded, and for
// subscription.upgrade_unapplied (paid too late to apply: refund it).
type SubscriptionUpgradeData struct {
	Subscription
	UpgradeInvoice struct {
		ID       string   `json:"id"`
		Number   string   `json:"number"`
		Total    int64    `json:"total"`
		Currency Currency `json:"currency"`
	} `json:"upgrade_invoice"`
}

// InvoiceDiscount is a one-off discount before tax: PercentBP or AmountOff, not both, not with a coupon. Drafts only.
type InvoiceDiscount struct {
	Name      string `json:"name,omitempty"`
	PercentBP int64  `json:"percent_bps,omitempty"`
	AmountOff int64  `json:"amount_off,omitempty"`
}
