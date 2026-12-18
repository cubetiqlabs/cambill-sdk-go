package cambill

import (
	"context"
	"net/http"
	"net/url"
)

// InvoicesService manages CamBill invoices and invoice lifecycle transitions.
type InvoicesService struct {
	http *transport
}

// Create creates a draft invoice via POST /v1/invoices.
func (s *InvoicesService) Create(ctx context.Context, input InvoiceInput, opts ...RequestOption) (*Invoice, error) {
	var out Invoice
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/invoices", nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve fetches an invoice by ID via GET /v1/invoices/{id}.
func (s *InvoicesService) Retrieve(ctx context.Context, id string, params *InvoiceRetrieveParams, opts ...RequestOption) (*Invoice, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if params != nil && params.Expand != "" {
		q.Set("expand", params.Expand)
	}
	var out Invoice
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/invoices/"+safeID, q, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update updates a draft invoice via PUT /v1/invoices/{id}.
func (s *InvoicesService) Update(ctx context.Context, id string, input InvoiceInput, opts ...RequestOption) (*Invoice, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Invoice
	if err := s.http.doJSON(ctx, http.MethodPut, "/v1/invoices/"+safeID, nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes a draft invoice via DELETE /v1/invoices/{id}.
func (s *InvoicesService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	safeID, err := validateResourceID(id)
	if err != nil {
		return err
	}
	return s.http.doJSON(ctx, http.MethodDelete, "/v1/invoices/"+safeID, nil, nil, nil, opts...)
}

// Finalize finalizes a draft invoice via POST /v1/invoices/{id}/finalize.
func (s *InvoicesService) Finalize(ctx context.Context, id string, opts ...RequestOption) (*Invoice, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Invoice
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/invoices/"+safeID+"/finalize", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// ApplyCoupon puts a coupon on an issued invoice that has no payment or
// discount yet, via POST /v1/invoices/{id}/apply-coupon.
func (s *InvoicesService) ApplyCoupon(ctx context.Context, id, coupon string, opts ...RequestOption) (*Invoice, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Invoice
	body := map[string]string{"coupon": coupon}
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/invoices/"+safeID+"/apply-coupon", nil, body, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Void voids an open invoice via POST /v1/invoices/{id}/void.
func (s *InvoicesService) Void(ctx context.Context, id string, opts ...RequestOption) (*Invoice, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Invoice
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/invoices/"+safeID+"/void", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Duplicate clones an invoice into a new draft via POST /v1/invoices/{id}/duplicate.
func (s *InvoicesService) Duplicate(ctx context.Context, id string, opts ...RequestOption) (*Invoice, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Invoice
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/invoices/"+safeID+"/duplicate", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Events returns paginated activity events for an invoice via GET /v1/invoices/{id}/events.
func (s *InvoicesService) Events(ctx context.Context, id string, params *ListParams, opts ...RequestOption) (*Page[ActivityEvent], error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	applyListParams(q, params)
	var out Page[ActivityEvent]
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/invoices/"+safeID+"/events", q, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
