package cambill

import (
	"context"
	"net/http"
	"net/url"
)

// CustomersService manages CamBill customers.
type CustomersService struct {
	http *transport
}

// Create creates a customer via POST /v1/customers.
func (s *CustomersService) Create(ctx context.Context, input CustomerInput, opts ...RequestOption) (*Customer, error) {
	var out Customer
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/customers", nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve fetches a customer by ID via GET /v1/customers/{id}.
func (s *CustomersService) Retrieve(ctx context.Context, id string, opts ...RequestOption) (*Customer, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Customer
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/customers/"+safeID, nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns a paginated list of customers via GET /v1/customers.
func (s *CustomersService) List(ctx context.Context, params *CustomerListParams, opts ...RequestOption) (*Page[Customer], error) {
	q := url.Values{}
	if params != nil {
		applyListParams(q, &params.ListParams)
		if params.ExternalID != "" {
			q.Set("external_id", params.ExternalID)
		}
		if params.Email != "" {
			q.Set("email", params.Email)
		}
	}
	var out Page[Customer]
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/customers", q, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update updates a customer by ID via PUT /v1/customers/{id}.
func (s *CustomersService) Update(ctx context.Context, id string, input CustomerInput, opts ...RequestOption) (*Customer, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Customer
	if err := s.http.doJSON(ctx, http.MethodPut, "/v1/customers/"+safeID, nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes a customer by ID via DELETE /v1/customers/{id}.
func (s *CustomersService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	safeID, err := validateResourceID(id)
	if err != nil {
		return err
	}
	return s.http.doJSON(ctx, http.MethodDelete, "/v1/customers/"+safeID, nil, nil, nil, opts...)
}

// CreatePortalToken creates or replaces the customer's portal link via
// POST /v1/customers/{id}/portal-token. The link is returned once.
func (s *CustomersService) CreatePortalToken(ctx context.Context, id string, opts ...RequestOption) (*PortalToken, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out PortalToken
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/customers/"+safeID+"/portal-token", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// RevokePortalToken ends the customer's portal access via
// DELETE /v1/customers/{id}/portal-token.
func (s *CustomersService) RevokePortalToken(ctx context.Context, id string, opts ...RequestOption) error {
	safeID, err := validateResourceID(id)
	if err != nil {
		return err
	}
	return s.http.doJSON(ctx, http.MethodDelete, "/v1/customers/"+safeID+"/portal-token", nil, nil, nil, opts...)
}
