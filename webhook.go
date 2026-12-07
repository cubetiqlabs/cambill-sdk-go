package cambill

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// VerifyWebhookInput configures VerifyWebhook and ConstructEvent.
type VerifyWebhookInput struct {
	// Payload is the exact raw HTTP request body bytes received from CamBill.
	Payload []byte

	// Signature is the raw X-Cambill-Signature header value ("t=<unix>,v1=<hex>[,v1=<hex>]").
	Signature string

	// Secret is the webhook signing secret (e.g. "whsec_...").
	Secret string

	// Tolerance is the maximum allowed clock skew / replay window.
	// Defaults to DefaultWebhookTolerance (300s) when zero.
	// Must not be negative (returns ErrInvalidInput if negative).
	Tolerance time.Duration

	// Now optionally overrides time.Now() for deterministic testing.
	Now time.Time
}

// SignWebhook computes an X-Cambill-Signature header ("t=<unix>,v1=<hex>")
// using HMAC-SHA256 over "<unix>.<payload>". Useful for tests and local fixtures.
func SignWebhook(payload []byte, secret string, at time.Time) string {
	if at.IsZero() {
		at = time.Now()
	}
	ts := at.Unix()
	mac := computeWebhookMAC(secret, ts, payload)
	return fmt.Sprintf("t=%d,v1=%s", ts, hex.EncodeToString(mac))
}

// VerifyWebhook verifies an X-Cambill-Signature header in constant time, supporting multiple
// v1 signatures for zero-downtime secret rotation. Returns *Error (status=400) on failure.
func VerifyWebhook(input VerifyWebhookInput) error {
	if strings.TrimSpace(input.Secret) == "" {
		return newSDKError(http.StatusBadRequest, "webhook secret is required", ErrInvalidSignature)
	}
	if strings.TrimSpace(input.Signature) == "" {
		return newSDKError(http.StatusBadRequest, "missing X-Cambill-Signature header", ErrInvalidSignature)
	}
	if input.Tolerance < 0 {
		return newSDKError(http.StatusBadRequest, "tolerance must be >= 0", ErrInvalidInput)
	}

	ts, v1Sigs, ok := parseSignatureHeader(input.Signature)
	if !ok || len(v1Sigs) == 0 {
		return newSDKError(http.StatusBadRequest, "malformed X-Cambill-Signature header", ErrInvalidSignature)
	}

	tolerance := input.Tolerance
	if tolerance == 0 {
		tolerance = DefaultWebhookTolerance
	}
	now := input.Now
	if now.IsZero() {
		now = time.Now()
	}
	diff := now.Unix() - ts
	if diff < 0 {
		diff = -diff
	}
	if float64(diff) > tolerance.Seconds() {
		return newSDKError(http.StatusBadRequest, "webhook timestamp outside tolerance window", ErrInvalidSignature)
	}

	expectedMAC := computeWebhookMAC(input.Secret, ts, input.Payload)
	for _, sigHex := range v1Sigs {
		if len(sigHex) != sha256.Size*2 {
			continue
		}
		actualMAC, err := hex.DecodeString(sigHex)
		if err != nil || len(actualMAC) != sha256.Size {
			continue
		}
		if hmac.Equal(expectedMAC, actualMAC) {
			return nil
		}
	}

	return newSDKError(http.StatusBadRequest, "webhook signature verification failed", ErrInvalidSignature)
}

// ConstructEvent verifies the webhook signature and parses the JSON payload into an Event.
func ConstructEvent(input VerifyWebhookInput) (*Event, error) {
	if err := VerifyWebhook(input); err != nil {
		return nil, err
	}
	var evt Event
	if err := json.Unmarshal(input.Payload, &evt); err != nil {
		return nil, newSDKError(http.StatusBadRequest, "webhook payload is not valid JSON", ErrInvalidPayload)
	}
	return &evt, nil
}

// DecodeEventData unmarshals evt.Data into a strongly typed struct T.
func DecodeEventData[T any](evt *Event) (*T, error) {
	if evt == nil || len(evt.Data) == 0 {
		return nil, newSDKError(http.StatusBadRequest, "event data is empty", ErrInvalidPayload)
	}
	var out T
	if err := json.Unmarshal(evt.Data, &out); err != nil {
		return nil, newSDKError(http.StatusBadRequest, fmt.Sprintf("decode event data: %v", err), ErrInvalidPayload)
	}
	return &out, nil
}

// HTTPWebhookConfig configures VerifyHTTPRequest.
type HTTPWebhookConfig struct {
	Tolerance    time.Duration
	MaxBodyBytes int64
	Now          time.Time
}

// VerifyHTTPRequest reads a bounded HTTP request body from r, verifies X-Cambill-Signature,
// and returns the parsed Event.
func VerifyHTTPRequest(r *http.Request, secret string, cfg *HTTPWebhookConfig) (*Event, error) {
	if r == nil || r.Body == nil {
		return nil, newSDKError(http.StatusBadRequest, "request body is required", ErrInvalidInput)
	}

	maxBytes := DefaultMaxWebhookBodyBytes
	var tolerance time.Duration
	var now time.Time
	if cfg != nil {
		if cfg.MaxBodyBytes > 0 {
			maxBytes = cfg.MaxBodyBytes
		}
		tolerance = cfg.Tolerance
		now = cfg.Now
	}

	raw, err := io.ReadAll(io.LimitReader(r.Body, maxBytes+1))
	if err != nil {
		return nil, newSDKError(http.StatusBadRequest, fmt.Sprintf("read webhook body: %v", err), err)
	}
	if int64(len(raw)) > maxBytes {
		return nil, newSDKError(http.StatusRequestEntityTooLarge, fmt.Sprintf("webhook body exceeded limit of %d bytes", maxBytes), ErrInvalidPayload)
	}

	return ConstructEvent(VerifyWebhookInput{
		Payload:   raw,
		Signature: r.Header.Get(WebhookSignatureHeader),
		Secret:    secret,
		Tolerance: tolerance,
		Now:       now,
	})
}

func computeWebhookMAC(secret string, ts int64, payload []byte) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(ts, 10)))
	mac.Write([]byte{'.'})
	mac.Write(payload)
	return mac.Sum(nil)
}

func parseSignatureHeader(header string) (int64, []string, bool) {
	var (
		hasTS bool
		ts    int64
		sigs  []string
	)
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		k, v, found := strings.Cut(part, "=")
		if !found {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		switch k {
		case "t":
			parsed, err := strconv.ParseInt(v, 10, 64)
			if err != nil || parsed < 0 {
				return 0, nil, false
			}
			ts = parsed
			hasTS = true
		case "v1":
			if v != "" {
				sigs = append(sigs, v)
			}
		}
	}
	if !hasTS {
		return 0, nil, false
	}
	return ts, sigs, true
}
