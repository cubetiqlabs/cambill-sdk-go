package cambill

import "time"

const (
	// SDKName is the canonical name of this Go SDK.
	SDKName = "cambill-sdk-go"

	// SDKVersion is the current semantic version of this Go SDK (aligned with @cubis/cambill v0.12.0).
	SDKVersion = "0.12.0"

	// DefaultUserAgent is sent in User-Agent unless overridden via WithUserAgent.
	DefaultUserAgent = SDKName + "/" + SDKVersion

	// DefaultBaseURL is the production CamBill API endpoint.
	DefaultBaseURL = "https://cambill.cubis.tech"

	// DefaultTimeout is the default per-attempt HTTP timeout (30 seconds).
	DefaultTimeout = 30 * time.Second

	// DefaultKHQRTimeout is the default timeout for RenderKHQR (15 seconds).
	DefaultKHQRTimeout = 15 * time.Second

	// DefaultMaxRetries is the default number of retries after transient 429/5xx/network failures.
	DefaultMaxRetries = 2

	// RetryCap is the maximum delay honored for Retry-After or exponential backoff (30 seconds).
	RetryCap = 30 * time.Second

	// DefaultMaxResponseBytes caps API response body reads at 10 MiB to guard against memory exhaustion.
	DefaultMaxResponseBytes int64 = 10 << 20

	// DefaultWebhookTolerance is the default replay-protection window for webhook signatures (300 seconds).
	DefaultWebhookTolerance = 300 * time.Second

	// DefaultMaxWebhookBodyBytes caps HTTP webhook body reads at 1 MiB.
	DefaultMaxWebhookBodyBytes int64 = 1 << 20

	// WebhookSignatureHeader is the HTTP header carrying CamBill webhook signatures.
	WebhookSignatureHeader = "X-Cambill-Signature"

	// EnvAPIKey is the environment variable read by NewFromEnv for the API key.
	EnvAPIKey = "CAMBILL_API_KEY"

	// EnvBaseURL is the optional environment variable read by NewFromEnv for the base URL.
	EnvBaseURL = "CAMBILL_BASE_URL"

	// EnvWebhookSecret is the standard environment variable name for the CamBill webhook secret.
	EnvWebhookSecret = "CAMBILL_WEBHOOK_SECRET"
)
