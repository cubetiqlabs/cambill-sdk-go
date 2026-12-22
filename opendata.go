package cambill

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"time"
)

// OpenDataMode picks live or sandbox statistics.
type OpenDataMode string

const (
	OpenDataLive OpenDataMode = "live"
	OpenDataTest OpenDataMode = "test"
)

// OpenData is CamBill's public statistics: one frozen snapshot a day. Money is
// in minor units, dates are UTC. See GET /v1/opendata.
type OpenData struct {
	Mode        OpenDataMode `json:"mode"`
	Day         string       `json:"day"`     // YYYY-MM-DD
	Through     string       `json:"through"` // figures stop at 00:00 UTC of this day
	GeneratedAt string       `json:"generated_at"`
	WindowDays  int          `json:"window_days"`
	Merchants   struct {
		Total    int64 `json:"total"`
		Verified int64 `json:"verified"`
		New30d   int64 `json:"new_30d"`
	} `json:"merchants"`
	Payments struct {
		Settled           int64 `json:"settled"`
		Settled30d        int64 `json:"settled_30d"`
		Created30d        int64 `json:"created_30d"`
		SuccessRateBPS30d int64 `json:"success_rate_bps_30d"`
	} `json:"payments"`
	Invoices struct {
		Issued30d int64 `json:"issued_30d"`
		Paid30d   int64 `json:"paid_30d"`
	} `json:"invoices"`
	ActiveSubscriptions int64 `json:"active_subscriptions"`
	Volume              []struct {
		Currency string `json:"currency"`
		Payments int64  `json:"payments"`
		Amount   int64  `json:"amount"`
		Amount30 int64  `json:"amount_30d"`
	} `json:"volume"`
	Daily []struct {
		Date           string `json:"date"`
		Payments       int64  `json:"payments"`
		InvoicesIssued int64  `json:"invoices_issued"`
		InvoicesPaid   int64  `json:"invoices_paid"`
	} `json:"daily"`
	DailyVolume []struct {
		Date     string `json:"date"`
		Currency string `json:"currency"`
		Payments int64  `json:"payments"`
		Amount   int64  `json:"amount"`
	} `json:"daily_volume"`
	Methods []struct {
		Method   string `json:"method"`
		Payments int64  `json:"payments"`
	} `json:"methods"`
	MerchantGrowth []struct {
		Week string `json:"week"` // the Monday, UTC
		New  int64  `json:"new"`
	} `json:"merchant_growth"`
	// VolumeWithheld is true when money is left out: too few merchants have settled a payment.
	VolumeWithheld bool `json:"volume_withheld,omitempty"`
	// SettlingMerchants counts merchants that have settled a payment (money is shown from 5).
	SettlingMerchants int64 `json:"settling_merchants,omitempty"`
	// Agents counts AI apps connected through MCP. Nil in older snapshots.
	Agents *OpenDataAgents `json:"agents,omitempty"`
}

// OpenDataAgents is counts only: no app, person or merchant is named.
type OpenDataAgents struct {
	// Withheld is true when fewer than 5 people have connected an app.
	Withheld     bool  `json:"withheld,omitempty"`
	Connections  int64 `json:"connections"`
	New30d       int64 `json:"new_30d"`
	Requests30d  int64 `json:"requests_30d"`
	ToolCalls30d int64 `json:"tool_calls_30d"`
	Errors30d    int64 `json:"errors_30d"`
	Tools        []struct {
		Tool  string `json:"tool"`
		Calls int64  `json:"calls"`
	} `json:"tools"`
	Daily []struct {
		Date      string `json:"date"`
		Requests  int64  `json:"requests"`
		ToolCalls int64  `json:"tool_calls"`
		Errors    int64  `json:"errors"`
	} `json:"daily"`
}

// OpenDataOptions configures GetOpenData and ListOpenDataDays. No API key is needed.
type OpenDataOptions struct {
	// Day is a past snapshot (YYYY-MM-DD); the newest when empty.
	Day string
	// Mode is OpenDataLive (default) or OpenDataTest.
	Mode OpenDataMode
	// BaseURL overrides DefaultBaseURL.
	BaseURL string
	// Timeout overrides DefaultKHQRTimeout (15s).
	Timeout time.Duration
	// HTTPClient optionally supplies a custom HTTPDoer.
	HTTPClient HTTPDoer
}

var openDataDay = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

func openDataGet(ctx context.Context, path string, q url.Values, opts *OpenDataOptions, out any) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if opts == nil {
		opts = &OpenDataOptions{}
	}
	rawBase := opts.BaseURL
	if rawBase == "" {
		rawBase = DefaultBaseURL
	}
	base, err := normalizeBaseURL(rawBase)
	if err != nil {
		return err
	}
	if opts.Mode != "" {
		q.Set("mode", string(opts.Mode))
	}
	target := base + path
	if len(q) > 0 {
		target += "?" + q.Encode()
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = DefaultKHQRTimeout
	}
	body, err := publicGet(ctx, opts.HTTPClient, timeout, target)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(body, out); err != nil {
		return newSDKError(0, "open data response is not valid JSON", err)
	}
	return nil
}

// GetOpenData returns the newest snapshot, or the one for opts.Day.
func GetOpenData(ctx context.Context, opts *OpenDataOptions) (*OpenData, error) {
	q := url.Values{}
	if opts != nil && opts.Day != "" {
		if !openDataDay.MatchString(opts.Day) {
			return nil, newSDKError(0, "day must be YYYY-MM-DD", ErrInvalidInput)
		}
		q.Set("day", opts.Day)
	}
	var out OpenData
	if err := openDataGet(ctx, "/v1/opendata", q, opts, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ListOpenDataDays returns the days that have a snapshot, newest first.
func ListOpenDataDays(ctx context.Context, opts *OpenDataOptions) ([]string, error) {
	var out struct {
		Data []string `json:"data"`
	}
	if err := openDataGet(ctx, "/v1/opendata/days", url.Values{}, opts, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}
