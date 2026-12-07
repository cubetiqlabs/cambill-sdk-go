package cambill

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// ProductsService manages CamBill products.
type ProductsService struct {
	http *transport
}

// Create creates a product via POST /v1/products.
func (s *ProductsService) Create(ctx context.Context, input ProductInput, opts ...RequestOption) (*Product, error) {
	var out Product
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/products", nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve fetches a product by ID via GET /v1/products/{id}.
func (s *ProductsService) Retrieve(ctx context.Context, id string, opts ...RequestOption) (*Product, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Product
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/products/"+safeID, nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns a paginated list of products via GET /v1/products.
func (s *ProductsService) List(ctx context.Context, params *ProductListParams, opts ...RequestOption) (*Page[Product], error) {
	q := url.Values{}
	if params != nil {
		applyListParams(q, &params.ListParams)
		if params.Active != nil {
			q.Set("active", strconv.FormatBool(*params.Active))
		}
	}
	var out Page[Product]
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/products", q, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update updates a product by ID via PUT /v1/products/{id}.
func (s *ProductsService) Update(ctx context.Context, id string, input ProductInput, opts ...RequestOption) (*Product, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Product
	if err := s.http.doJSON(ctx, http.MethodPut, "/v1/products/"+safeID, nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// PricesService manages CamBill prices.
type PricesService struct {
	http *transport
}

// Create creates a price via POST /v1/prices.
func (s *PricesService) Create(ctx context.Context, input PriceInput, opts ...RequestOption) (*Price, error) {
	var out Price
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/prices", nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve fetches a price by ID via GET /v1/prices/{id}.
func (s *PricesService) Retrieve(ctx context.Context, id string, opts ...RequestOption) (*Price, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Price
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/prices/"+safeID, nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns a paginated list of prices via GET /v1/prices.
func (s *PricesService) List(ctx context.Context, params *PriceListParams, opts ...RequestOption) (*Page[Price], error) {
	q := url.Values{}
	if params != nil {
		applyListParams(q, &params.ListParams)
		if params.Product != "" {
			q.Set("product", params.Product)
		}
		if params.Type != "" {
			q.Set("type", string(params.Type))
		}
		if params.Active != nil {
			q.Set("active", strconv.FormatBool(*params.Active))
		}
	}
	var out Page[Price]
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/prices", q, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update updates a price by ID via PUT /v1/prices/{id}.
func (s *PricesService) Update(ctx context.Context, id string, input PriceUpdate, opts ...RequestOption) (*Price, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Price
	if err := s.http.doJSON(ctx, http.MethodPut, "/v1/prices/"+safeID, nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
