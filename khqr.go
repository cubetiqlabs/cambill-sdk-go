package cambill

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// KHQRFormat selects the output image format for KHQR rendering.
type KHQRFormat string

const (
	// KHQRFormatSVG renders a 300x450 SVG card (default).
	KHQRFormatSVG KHQRFormat = "svg"
	// KHQRFormatPNG renders a 600x900 PNG card.
	KHQRFormatPNG KHQRFormat = "png"
)

// KHQROptions configures KHQRImageURL and RenderKHQR.
type KHQROptions struct {
	// BaseURL overrides DefaultBaseURL ("https://cambill.cubis.tech").
	BaseURL string

	// Format selects KHQRFormatSVG (default) or KHQRFormatPNG.
	Format KHQRFormat

	// Timeout overrides DefaultKHQRTimeout (15s) for RenderKHQR.
	Timeout time.Duration

	// HTTPClient optionally supplies a custom HTTPDoer for RenderKHQR.
	HTTPClient HTTPDoer
}

// KHQRImageURL builds the public GET /v1/khqr image URL for a KHQR EMV string.
// No API key is required.
func KHQRImageURL(qrString string, opts *KHQROptions) (string, error) {
	cleanQR := strings.TrimSpace(qrString)
	if cleanQR == "" {
		return "", newSDKError(0, "qr_string is required", ErrInvalidInput)
	}

	rawBase := DefaultBaseURL
	format := KHQRFormatSVG
	if opts != nil {
		if strings.TrimSpace(opts.BaseURL) != "" {
			rawBase = opts.BaseURL
		}
		if opts.Format != "" {
			format = opts.Format
		}
	}

	base, err := normalizeBaseURL(rawBase)
	if err != nil {
		return "", err
	}

	q := url.Values{}
	q.Set("qr_string", cleanQR)
	if format == KHQRFormatPNG {
		q.Set("format", "png")
	}
	return base + "/v1/khqr?" + q.Encode(), nil
}

// RenderKHQR fetches the rendered KHQR card bytes (SVG XML or PNG binary) from /v1/khqr.
// No API key is required.
func RenderKHQR(ctx context.Context, qrString string, opts *KHQROptions) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	targetURL, err := KHQRImageURL(qrString, opts)
	if err != nil {
		return nil, err
	}

	timeout := DefaultKHQRTimeout
	var doer HTTPDoer
	if opts != nil {
		if opts.Timeout > 0 {
			timeout = opts.Timeout
		}
		doer = opts.HTTPClient
	}
	return publicGet(ctx, doer, timeout, targetURL)
}

// publicGet reads a public (keyless) URL: no redirects, a size cap, and the
// API's problem+json turned into an *Error.
func publicGet(ctx context.Context, doer HTTPDoer, timeout time.Duration, targetURL string) ([]byte, error) {
	if doer == nil {
		doer = &http.Client{
			Transport: &http.Transport{
				ForceAttemptHTTP2: true,
				TLSClientConfig:   &tls.Config{MinVersion: tls.VersionTLS12},
			},
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return errRedirectDisallowed
			},
		}
	}

	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, newSDKError(0, fmt.Sprintf("build request: %v", err), err)
	}
	req.Header.Set("User-Agent", DefaultUserAgent)

	resp, err := doer.Do(req)
	if err != nil {
		return nil, newSDKError(0, fmt.Sprintf("request failed: %v", err), err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()
	}()

	body, err := io.ReadAll(io.LimitReader(resp.Body, DefaultMaxResponseBytes+1))
	if err != nil {
		return nil, newSDKError(0, fmt.Sprintf("read response: %v", err), err)
	}
	if int64(len(body)) > DefaultMaxResponseBytes {
		return nil, newSDKError(0, "response exceeded maximum size", nil)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseAPIError(resp.StatusCode, resp.Header, body)
	}
	return body, nil
}
