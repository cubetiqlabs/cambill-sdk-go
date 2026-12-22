package cambill

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	mathrand "math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	apiKeyPrefixRe = regexp.MustCompile(`^khpay_(test|live)_`)
	invalidIDRe    = regexp.MustCompile(`[/\\%\s\x00-\x1f\x7f]`)
)

// errRedirectDisallowed is returned by CheckRedirect to mirror fetch's redirect: "error".
var errRedirectDisallowed = errors.New("redirects are not allowed")

type transport struct {
	baseURL          string
	apiKey           string
	userAgent        string
	timeout          time.Duration
	maxRetries       int
	extraHeaders     map[string]string
	maxResponseBytes int64
	doer             HTTPDoer
}

func newTransport(cfg Config) (*transport, error) {
	apiKey := strings.TrimSpace(cfg.APIKey)
	if !apiKeyPrefixRe.MatchString(apiKey) {
		return nil, newSDKError(0, "apiKey must start with khpay_test_ or khpay_live_", ErrInvalidConfig)
	}

	rawBase := cfg.BaseURL
	if strings.TrimSpace(rawBase) == "" {
		rawBase = DefaultBaseURL
	}
	normalizedBase, err := normalizeBaseURL(rawBase)
	if err != nil {
		return nil, err
	}

	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	maxRetries := cfg.MaxRetries
	if maxRetries == 0 {
		maxRetries = DefaultMaxRetries
	} else if maxRetries < 0 {
		maxRetries = 0
	}

	maxResp := cfg.MaxResponseBytes
	if maxResp <= 0 {
		maxResp = DefaultMaxResponseBytes
	}

	ua := strings.TrimSpace(cfg.UserAgent)
	if ua == "" {
		ua = DefaultUserAgent
	}

	var extra map[string]string
	if len(cfg.Headers) > 0 {
		extra = make(map[string]string, len(cfg.Headers))
		for k, v := range cfg.Headers {
			extra[k] = v
		}
	}

	doer := cfg.HTTPClient
	if doer == nil {
		tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
		if cfg.TLSConfig != nil {
			tlsCfg = cfg.TLSConfig.Clone()
			if tlsCfg.MinVersion == 0 {
				tlsCfg.MinVersion = tls.VersionTLS12
			}
		}

		baseTransport := &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   10 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   32,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
			TLSClientConfig:       tlsCfg,
		}

		doer = &http.Client{
			Transport: baseTransport,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return errRedirectDisallowed
			},
		}
	}

	if c, ok := doer.(*http.Client); ok && cfg.HTTPClient != nil {
		// Go forwards x-api-key to a redirect's host, so a caller's client must not follow one.
		// A copy, so theirs is left as it was. Any other HTTPDoer is on its own.
		noRedirects := *c
		noRedirects.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return errRedirectDisallowed }
		doer = &noRedirects
	}

	return &transport{
		baseURL:          normalizedBase,
		apiKey:           apiKey,
		userAgent:        ua,
		timeout:          timeout,
		maxRetries:       maxRetries,
		extraHeaders:     extra,
		maxResponseBytes: maxResp,
		doer:             doer,
	}, nil
}

func (t *transport) doJSON(
	ctx context.Context,
	method string,
	path string,
	query url.Values,
	reqBody any,
	out any,
	opts ...RequestOption,
) error {
	if ctx == nil {
		ctx = context.Background()
	}

	var rc requestConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&rc)
		}
	}

	// Generate Idempotency-Key once before the retry loop on POST requests.
	idempotencyKey := strings.TrimSpace(rc.idempotencyKey)
	if idempotencyKey == "" && method == http.MethodPost {
		var err error
		idempotencyKey, err = newUUIDv4()
		if err != nil {
			return newSDKError(0, fmt.Sprintf("generate idempotency key: %v", err), err)
		}
	}

	var encodedBody []byte
	hasBody := reqBody != nil
	if hasBody {
		var err error
		encodedBody, err = json.Marshal(reqBody)
		if err != nil {
			return newSDKError(0, fmt.Sprintf("marshal request body: %v", err), err)
		}
	}

	targetURL := t.baseURL + path
	if len(query) > 0 {
		targetURL += "?" + query.Encode()
	}

	var lastErr error
	for attempt := 0; attempt <= t.maxRetries; attempt++ {
		if attempt > 0 {
			var retryAfter time.Duration
			if apiErr, ok := AsError(lastErr); ok {
				retryAfter = apiErr.RetryAfter
			}
			delay := computeBackoff(attempt-1, retryAfter)
			if err := sleepContext(ctx, delay); err != nil {
				return newSDKError(0, err.Error(), err)
			}
		}

		err := t.doAttempt(ctx, method, targetURL, encodedBody, hasBody, idempotencyKey, out)
		if err == nil {
			return nil
		}
		lastErr = err

		if ctx.Err() != nil {
			return err
		}
		if apiErr, ok := AsError(err); !ok || !apiErr.Retryable() {
			return err
		}
	}

	return lastErr
}

func (t *transport) doAttempt(
	ctx context.Context,
	method string,
	targetURL string,
	encodedBody []byte,
	hasBody bool,
	idempotencyKey string,
	out any,
) error {
	reqCtx := ctx
	var cancel context.CancelFunc
	if t.timeout > 0 {
		reqCtx, cancel = context.WithTimeout(ctx, t.timeout)
		defer cancel()
	}

	var bodyReader io.Reader
	if hasBody {
		bodyReader = bytes.NewReader(encodedBody)
	}

	req, err := http.NewRequestWithContext(reqCtx, method, targetURL, bodyReader)
	if err != nil {
		return newSDKError(0, fmt.Sprintf("build HTTP request: %v", err), err)
	}
	if hasBody {
		req.ContentLength = int64(len(encodedBody))
	}

	req.Header.Set("x-api-key", t.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", t.userAgent)
	for k, v := range t.extraHeaders {
		req.Header.Set(k, v)
	}
	if hasBody {
		req.Header.Set("Content-Type", "application/json")
	}
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}

	resp, err := t.doer.Do(req)
	if err != nil {
		if errors.Is(err, errRedirectDisallowed) {
			return newSDKError(0, "unexpected HTTP redirect rejected", err)
		}
		return newSDKError(0, fmt.Sprintf("request failed: %v", err), err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
	}()

	limited := io.LimitReader(resp.Body, t.maxResponseBytes+1)
	rawBody, err := io.ReadAll(limited)
	if err != nil {
		return newSDKError(0, fmt.Sprintf("read response body: %v", err), err)
	}
	if int64(len(rawBody)) > t.maxResponseBytes {
		return newSDKError(0, fmt.Sprintf("response body exceeded limit of %d bytes", t.maxResponseBytes), nil)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseAPIError(resp.StatusCode, resp.Header, rawBody)
	}

	if out != nil && len(rawBody) > 0 {
		if err := json.Unmarshal(rawBody, out); err != nil {
			return newSDKError(0, fmt.Sprintf("decode JSON response: %v", err), err)
		}
	}
	return nil
}

// computeBackoff honors Retry-After when present, otherwise uses exponential backoff
// starting at 300ms capped at 5s with 0.5..1.0 jitter, all hard-capped at RetryCap (30s).
func computeBackoff(attempt int, retryAfter time.Duration) time.Duration {
	if retryAfter > 0 {
		return min(retryAfter, RetryCap)
	}
	baseMs := math.Min(300.0*math.Pow(2, float64(attempt)), 5000.0)
	jitter := 0.5 + mathrand.Float64()/2.0
	d := time.Duration(baseMs*jitter) * time.Millisecond
	return min(d, RetryCap)
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func normalizeBaseURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", newSDKError(0, "baseURL is required", ErrInvalidConfig)
	}
	trimmed = strings.TrimRight(trimmed, "/")

	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return "", newSDKError(0, fmt.Sprintf("invalid baseURL %q", raw), ErrInvalidConfig)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && scheme != "http" {
		return "", newSDKError(0, fmt.Sprintf("baseURL must use http or https scheme, got %q", u.Scheme), ErrInvalidConfig)
	}
	if u.User != nil {
		return "", newSDKError(0, "baseURL must not contain embedded credentials", ErrInvalidConfig)
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", newSDKError(0, "baseURL must not contain query parameters or fragments", ErrInvalidConfig)
	}
	return trimmed, nil
}

// validateResourceID rejects empty, ".", "..", and path-traversal/control characters,
// returning the URL-escaped ID.
func validateResourceID(id string) (string, error) {
	if id == "" || id == "." || id == ".." || invalidIDRe.MatchString(id) {
		return "", newSDKError(0, "Invalid resource id", ErrInvalidID)
	}
	return url.PathEscape(id), nil
}

// newUUIDv4 generates an RFC 4122 version-4 UUID using crypto/rand.
func newUUIDv4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func applyListParams(q url.Values, p *ListParams) {
	if p == nil {
		return
	}
	if p.Page > 0 {
		q.Set("page", strconv.Itoa(p.Page))
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Q != "" {
		q.Set("q", p.Q)
	}
}
