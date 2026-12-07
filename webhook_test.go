package cambill_test

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	cambill "github.com/cubetiqlabs/cambill-sdk-go"
)

func TestWebhookSignVerifyRotateAndConstruct(t *testing.T) {
	secret := "whsec_cambill_secret"
	now := time.Unix(1790001000, 0)
	payload := []byte(`{"id":"evt_1","type":"payment_intent.succeeded","created_at":"2026-12-07T02:00:00Z","data":{"id":"pi_1","object":"payment_intent","mode":"live","amount":1000,"currency":"USD","status":"succeeded","created_at":"2026-12-07T01:55:00Z","settled_at":"2026-12-07T02:00:00Z"}}`)

	sig := cambill.SignWebhook(payload, secret, now)

	// Supports multiple v1= signatures during secret rotation.
	rotatedHeader := "t=1790001000,v1=0000000000000000000000000000000000000000000000000000000000000000," + sig[len("t=1790001000,"):]

	evt, err := cambill.ConstructEvent(cambill.VerifyWebhookInput{
		Payload:   payload,
		Signature: rotatedHeader,
		Secret:    secret,
		Now:       now.Add(10 * time.Second),
	})
	if err != nil {
		t.Fatalf("ConstructEvent with rotated header: %v", err)
	}
	if evt.Type != cambill.EventPaymentIntentSucceeded {
		t.Fatalf("unexpected event type %q", evt.Type)
	}

	pi, err := cambill.DecodeEventData[cambill.PaymentIntent](evt)
	if err != nil || pi.ID != "pi_1" || pi.Amount != 1000 {
		t.Fatalf("DecodeEventData: %+v err=%v", pi, err)
	}

	// Expired signature beyond 300s must fail with ErrInvalidSignature and status 400.
	err = cambill.VerifyWebhook(cambill.VerifyWebhookInput{
		Payload:   payload,
		Signature: sig,
		Secret:    secret,
		Now:       now.Add(301 * time.Second),
	})
	if !errors.Is(err, cambill.ErrInvalidSignature) {
		t.Fatalf("expected ErrInvalidSignature, got %v", err)
	}
	if apiErr, ok := cambill.AsError(err); !ok || !apiErr.IsStatus(http.StatusBadRequest) {
		t.Fatalf("expected status 400 error, got %v", err)
	}

	// HTTP helper verifies X-Cambill-Signature from *http.Request.
	req := httptest.NewRequest(http.MethodPost, "/webhooks/cambill", bytes.NewReader(payload))
	req.Header.Set(cambill.WebhookSignatureHeader, sig)
	httpEvt, err := cambill.VerifyHTTPRequest(req, secret, &cambill.HTTPWebhookConfig{Now: now})
	if err != nil || httpEvt.ID != "evt_1" {
		t.Fatalf("VerifyHTTPRequest: %+v err=%v", httpEvt, err)
	}
}
