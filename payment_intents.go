package cambill

import (
	"context"
	"net/http"
)

// PaymentIntentsService manages CamBill payment intents.
type PaymentIntentsService struct {
	http *transport
}

// Create creates a new payment intent via POST /v1/payment-intents.
func (s *PaymentIntentsService) Create(ctx context.Context, input PaymentIntentInput, opts ...RequestOption) (*PaymentIntent, error) {
	var out PaymentIntent
	if err := s.http.doJSON(ctx, http.MethodPost, "/v1/payment-intents", nil, input, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Retrieve fetches a payment intent by ID via GET /v1/payment-intents/{id}.
func (s *PaymentIntentsService) Retrieve(ctx context.Context, id string, opts ...RequestOption) (*PaymentIntent, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out PaymentIntent
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/payment-intents/"+safeID, nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}

// Status fetches the lightweight status of a payment intent via GET /v1/payment-intents/{id}/status.
func (s *PaymentIntentsService) Status(ctx context.Context, id string, opts ...RequestOption) (*PaymentIntentStatus, error) {
	safeID, err := validateResourceID(id)
	if err != nil {
		return nil, err
	}
	var out PaymentIntentStatus
	if err := s.http.doJSON(ctx, http.MethodGet, "/v1/payment-intents/"+safeID+"/status", nil, nil, &out, opts...); err != nil {
		return nil, err
	}
	return &out, nil
}
