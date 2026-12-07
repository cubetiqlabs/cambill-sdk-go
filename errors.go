package cambill

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrInvalidConfig indicates invalid client configuration (missing/invalid API key or base URL).
	ErrInvalidConfig = errors.New("cambill: invalid configuration")

	// ErrInvalidID indicates an invalid or unsafe resource identifier in a URL path.
	ErrInvalidID = errors.New("cambill: invalid resource id")

	// ErrInvalidInput indicates a missing or invalid request parameter.
	ErrInvalidInput = errors.New("cambill: invalid input")

	// ErrInvalidSignature indicates a webhook signature failed verification or expired.
	ErrInvalidSignature = errors.New("cambill: webhook signature is invalid or expired")

	// ErrInvalidPayload indicates a webhook payload could not be decoded as valid JSON.
	ErrInvalidPayload = errors.New("cambill: webhook payload is not valid JSON")
)

// ProblemBody represents an RFC 9457 Problem Details error response from CamBill.
type ProblemBody struct {
	Type    string `json:"type,omitempty"`
	Title   string `json:"title,omitempty"`
	Status  int    `json:"status,omitempty"`
	Detail  string `json:"detail,omitempty"`
	TraceID string `json:"trace_id,omitempty"`
}

// Error represents a structured error returned by the CamBill API or SDK.
// Status is 0 when the request never reached the API (network, redirect, timeout, or validation error).
type Error struct {
	Status     int
	Title      string
	Message    string
	TraceID    string
	RetryAfter time.Duration
	Problem    *ProblemBody
	Body       []byte
	Err        error
}

// Error implements the standard error interface.
func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.TraceID != "" && e.Status > 0 {
		return fmt.Sprintf("cambill: %s (status=%d, trace_id=%s)", e.Message, e.Status, e.TraceID)
	}
	if e.Status > 0 {
		return fmt.Sprintf("cambill: %s (status=%d)", e.Message, e.Status)
	}
	return fmt.Sprintf("cambill: %s", e.Message)
}

// Unwrap exposes the underlying sentinel or transport error for errors.Is / errors.As.
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// IsStatus reports whether the error has the given HTTP status code.
func (e *Error) IsStatus(status int) bool {
	return e != nil && e.Status == status
}

// Retryable reports whether the request failed with a retryable condition:
// HTTP 429, HTTP 5xx, or Status == 0 (network/timeout).
func (e *Error) Retryable() bool {
	if e == nil {
		return false
	}
	return e.Status == http.StatusTooManyRequests || e.Status >= 500 || e.Status == 0
}

// AsError extracts *Error from err using errors.As.
func AsError(err error) (*Error, bool) {
	var target *Error
	if errors.As(err, &target) {
		return target, true
	}
	return nil, false
}

func newSDKError(status int, message string, wrapped error) *Error {
	return &Error{
		Status:  status,
		Message: message,
		Err:     wrapped,
	}
}

func parseAPIError(status int, headers http.Header, body []byte) *Error {
	apiErr := &Error{
		Status:     status,
		Message:    fmt.Sprintf("CamBill returned HTTP %d", status),
		TraceID:    strings.TrimSpace(headers.Get("x-trace-id")),
		RetryAfter: parseRetryAfter(headers.Get("Retry-After")),
		Body:       body,
	}

	if len(body) > 0 {
		var problem ProblemBody
		if err := json.Unmarshal(body, &problem); err == nil {
			if problem.Type != "" || problem.Title != "" || problem.Detail != "" || problem.TraceID != "" {
				if problem.Status == 0 {
					problem.Status = status
				}
				apiErr.Problem = &problem
				apiErr.Title = problem.Title
			}
			switch {
			case problem.Detail != "":
				apiErr.Message = problem.Detail
			case problem.Title != "":
				apiErr.Message = problem.Title
			}
			if problem.TraceID != "" {
				apiErr.TraceID = problem.TraceID
			}
		}
	}

	return apiErr
}

func parseRetryAfter(raw string) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0
	}
	if secs, err := strconv.ParseFloat(raw, 64); err == nil {
		if secs > 0 {
			return time.Duration(secs * float64(time.Second))
		}
		return 0
	}
	if t, err := http.ParseTime(raw); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}
