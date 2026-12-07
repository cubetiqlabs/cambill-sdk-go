package cambill

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// CouponsService manages CamBill coupons and redemptions.
type CouponsService struct {
	http *transport
}

// Create creates a coupon via POST /v1/coupons.
func (s *CouponsService) Create(ctx context.Context, input CouponInput, opts ...RequestOption) (*Coupon, error) {
	var out Coupon
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/coupons", nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve fetches a coupon by ID via GET /v1/coupons/{id}.
func (s *CouponsService) Retrieve(ctx context.Context, id string, opts ...RequestOption) (*Coupon, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Coupon
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/coupons/"+safeID, nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns a paginated list of coupons via GET /v1/coupons.
func (s *CouponsService) List(ctx context.Context, params *CouponListParams, opts ...RequestOption) (*Page[Coupon], error) {
	q := url.Values{}
	if params != nil {
		applyListParams(q, &params.ListParams)
		if params.Active != nil {
			q.Set("active", strconv.FormatBool(*params.Active))
		}
	}
	var out Page[Coupon]
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/coupons", q, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update updates a coupon by ID via PUT /v1/coupons/{id}.
func (s *CouponsService) Update(ctx context.Context, id string, input CouponUpdate, opts ...RequestOption) (*Coupon, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Coupon
	if err := s.http.doJSON(ctx, http.MethodPut, "/v1/coupons/"+safeID, nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Redemptions returns a paginated list of coupon redemptions via GET /v1/coupons/{id}/redemptions.
func (s *CouponsService) Redemptions(ctx context.Context, id string, params *ListParams, opts ...RequestOption) (*Page[CouponRedemption], error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	applyListParams(q, params)
	var out Page[CouponRedemption]
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/coupons/"+safeID+"/redemptions", q, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// TaxRatesService manages CamBill tax rates.
type TaxRatesService struct {
	http *transport
}

// Create creates a tax rate via POST /v1/tax_rates.
func (s *TaxRatesService) Create(ctx context.Context, input TaxRateInput, opts ...RequestOption) (*TaxRate, error) {
	var out TaxRate
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/tax_rates", nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve fetches a tax rate by ID via GET /v1/tax_rates/{id}.
func (s *TaxRatesService) Retrieve(ctx context.Context, id string, opts ...RequestOption) (*TaxRate, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out TaxRate
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/tax_rates/"+safeID, nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns a paginated list of tax rates via GET /v1/tax_rates.
func (s *TaxRatesService) List(ctx context.Context, params *TaxRateListParams, opts ...RequestOption) (*Page[TaxRate], error) {
	q := url.Values{}
	if params != nil {
		applyListParams(q, &params.ListParams)
		if params.Active != nil {
			q.Set("active", strconv.FormatBool(*params.Active))
		}
	}
	var out Page[TaxRate]
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/tax_rates", q, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update updates a tax rate by ID via PUT /v1/tax_rates/{id}.
func (s *TaxRatesService) Update(ctx context.Context, id string, input TaxRateUpdate, opts ...RequestOption) (*TaxRate, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out TaxRate
	if err := s.http.doJSON(ctx, http.MethodPut, "/v1/tax_rates/"+safeID, nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete deletes a tax rate by ID via DELETE /v1/tax_rates/{id}.
func (s *TaxRatesService) Delete(ctx context.Context, id string, opts ...RequestOption) error {
	safeID, err := validateResourceID(id)
	if err != nil {
		return err
	}
	return s.http.doJSON(ctx, http.MethodDelete, "/v1/tax_rates/"+safeID, nil, nil, nil, opts...)
}
