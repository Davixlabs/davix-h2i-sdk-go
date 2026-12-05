package h2i

// Kind says what went wrong, in the same groups the other Davix H2I SDKs use.
type Kind string

// The kinds of Error.
const (
	KindValidation Kind = "validation"
	KindUpload     Kind = "upload"
	KindAuth       Kind = "auth"
	KindPlan       Kind = "plan"
	KindQuota      Kind = "quota"
	KindRateLimit  Kind = "rate_limit"
	KindProcessing Kind = "processing"
	KindServer     Kind = "server"
	KindNotFound   Kind = "not_found"
	KindConflict   Kind = "conflict"
	KindAI         Kind = "ai"
	KindKey        Kind = "key"
	KindJob        Kind = "job"
	KindSignedURL  Kind = "signed_url"
	KindAPI        Kind = "api"
	KindNetwork    Kind = "network"
	KindTimeout    Kind = "timeout"
	// KindConfig: the SDK was used wrongly (a bad option, a forbidden path, an invalid parameter).
	KindConfig Kind = "config"
)

// Error is the error of every failed call. Use errors.As(err, &e) and look at e.Kind or e.Code.
type Error struct {
	Kind       Kind
	Message    string
	Code       string // the API's error code, for example "invalid_parameter"
	Status     int    // HTTP status; 0 for network and client-side errors
	Hint       string
	Details    map[string]any
	RequestID  string
	RenewalURL string
	Retryable  bool
	RetryAfter float64 // seconds; 0 when the server did not say
	HasRetry   bool    // true when the server said how long to wait
	Body       any
	Cause      error
}

func (e *Error) Error() string { return "davix h2i: " + e.Message }

// Unwrap gives the underlying network error.
func (e *Error) Unwrap() error { return e.Cause }

func configError(message string) *Error { return &Error{Kind: KindConfig, Message: message} }

var kindByFamily = map[string]Kind{
	"request": KindValidation, "upload": KindUpload, "auth": KindAuth, "plan": KindPlan, "quota": KindQuota, "processing": KindProcessing,
	"server": KindServer, "ai": KindAI, "keys": KindKey, "jobs": KindJob, "signed-url": KindSignedURL,
}

func kindFor(status int, family string) Kind {
	byFamily, known := kindByFamily[family]
	switch {
	case status == 429:
		return KindRateLimit
	case status == 404 && !known:
		return KindNotFound
	case status == 409:
		return KindConflict
	case known:
		return byFamily
	case status >= 500:
		return KindServer
	case status == 401 || status == 403:
		return KindAuth
	}
	return KindAPI
}
