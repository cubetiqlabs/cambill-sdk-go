package cambill

import "os"

// Client is a thread-safe CamBill API client.
// Create one instance with New, NewWithConfig, or NewFromEnv and reuse it across goroutines
// to take advantage of HTTP/2 and TCP connection pooling.
type Client struct {
	http *transport

	PaymentIntents *PaymentIntentsService
	Customers      *CustomersService
	Products       *ProductsService
	Prices         *PricesService
	Coupons        *CouponsService
	TaxRates       *TaxRatesService
	Invoices       *InvoicesService
	Subscriptions  *SubscriptionsService
}

// New creates a CamBill Client using the provided API key and functional Options.
func New(apiKey string, opts ...Option) (*Client, error) {
	cfg := Config{APIKey: apiKey}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return NewWithConfig(cfg)
}

// NewWithConfig creates a CamBill Client from an explicit Config struct.
func NewWithConfig(cfg Config) (*Client, error) {
	tr, err := newTransport(cfg)
	if err != nil {
		return nil, err
	}
	return &Client{
		http:           tr,
		PaymentIntents: &PaymentIntentsService{http: tr},
		Customers:      &CustomersService{http: tr},
		Products:       &ProductsService{http: tr},
		Prices:         &PricesService{http: tr},
		Coupons:        &CouponsService{http: tr},
		TaxRates:       &TaxRatesService{http: tr},
		Invoices:       &InvoicesService{http: tr},
		Subscriptions:  &SubscriptionsService{http: tr},
	}, nil
}

// NewFromEnv creates a CamBill Client reading CAMBILL_API_KEY and optional CAMBILL_BASE_URL
// from environment variables. Any provided Option overrides environment defaults.
func NewFromEnv(opts ...Option) (*Client, error) {
	cfg := Config{
		APIKey:  os.Getenv(EnvAPIKey),
		BaseURL: os.Getenv(EnvBaseURL),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return NewWithConfig(cfg)
}
