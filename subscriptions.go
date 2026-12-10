package cambill

import (
	"context"
	"net/http"
	"net/url"
)

// SubscriptionsService manages CamBill subscriptions and upgrades.
type SubscriptionsService struct {
	http *transport
}

// Create creates a subscription via POST /v1/subscriptions.
func (s *SubscriptionsService) Create(ctx context.Context, input SubscriptionInput, opts ...RequestOption) (*Subscription, error) {
	var out Subscription
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/subscriptions", nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve fetches a subscription by ID via GET /v1/subscriptions/{id}.
func (s *SubscriptionsService) Retrieve(ctx context.Context, id string, params *SubscriptionRetrieveParams, opts ...RequestOption) (*Subscription, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if params != nil && params.Expand != "" {
		q.Set("expand", params.Expand)
	}
	var out Subscription
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/subscriptions/"+safeID, q, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns a paginated list of subscriptions via GET /v1/subscriptions.
func (s *SubscriptionsService) List(ctx context.Context, params *SubscriptionListParams, opts ...RequestOption) (*Page[Subscription], error) {
	q := url.Values{}
	if params != nil {
		applyListParams(q, &params.ListParams)
		if params.Customer != "" {
			q.Set("customer", params.Customer)
		}
		if params.CustomerExternalID != "" {
			q.Set("customer_external_id", params.CustomerExternalID)
		}
		if params.Product != "" {
			q.Set("product", params.Product)
		}
		if params.ProductExternalID != "" {
			q.Set("product_external_id", params.ProductExternalID)
		}
		if params.Price != "" {
			q.Set("price", params.Price)
		}
		if params.Coupon != "" {
			q.Set("coupon", params.Coupon)
		}
		if params.Status != "" {
			q.Set("status", string(params.Status))
		}
		if params.Expand != "" {
			q.Set("expand", params.Expand)
		}
	}
	var out Page[Subscription]
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/subscriptions", q, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Update updates a subscription via PUT /v1/subscriptions/{id}.
func (s *SubscriptionsService) Update(ctx context.Context, id string, input SubscriptionInput, opts ...RequestOption) (*Subscription, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Subscription
	if err := s.http.doJSON(ctx, http.MethodPut, "/v1/subscriptions/"+safeID, nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Pause pauses an active subscription via POST /v1/subscriptions/{id}/pause.
func (s *SubscriptionsService) Pause(ctx context.Context, id string, opts ...RequestOption) (*Subscription, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Subscription
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/subscriptions/"+safeID+"/pause", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Advance bills the next period now via POST /v1/subscriptions/{id}/advance. Test mode only.
func (s *SubscriptionsService) Advance(ctx context.Context, id string, opts ...RequestOption) (*Subscription, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Subscription
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/subscriptions/"+safeID+"/advance", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Resume resumes a paused subscription via POST /v1/subscriptions/{id}/resume.
func (s *SubscriptionsService) Resume(ctx context.Context, id string, opts ...RequestOption) (*Subscription, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Subscription
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/subscriptions/"+safeID+"/resume", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Cancel cancels a subscription via POST /v1/subscriptions/{id}/cancel.
func (s *SubscriptionsService) Cancel(ctx context.Context, id string, params *SubscriptionCancelParams, opts ...RequestOption) (*Subscription, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var body any
	if params != nil {
		body = params
	}
	var out Subscription
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/subscriptions/"+safeID+"/cancel", nil, body, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// PreviewUpgrade previews prorated upgrade charges via POST /v1/subscriptions/{id}/upgrade/preview.
func (s *SubscriptionsService) PreviewUpgrade(ctx context.Context, id string, input SubscriptionUpgradeInput, opts ...RequestOption) (*SubscriptionUpgradePreview, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out SubscriptionUpgradePreview
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/subscriptions/"+safeID+"/upgrade/preview", nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Upgrade executes a subscription upgrade via POST /v1/subscriptions/{id}/upgrade.
func (s *SubscriptionsService) Upgrade(ctx context.Context, id string, input SubscriptionUpgradeInput, opts ...RequestOption) (*Subscription, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out Subscription
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/subscriptions/"+safeID+"/upgrade", nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
