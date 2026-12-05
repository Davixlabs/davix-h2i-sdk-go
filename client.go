// Package h2i is the official Go SDK for the Davix H2I API.
//
//	client, err := h2i.New(os.Getenv("DAVIX_H2I_API_KEY"))
//	result, err := client.Images().Resize(ctx, h2i.Params{"images": "photo.jpg", "width": 800})
package h2i

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

// DefaultBaseURL is the hosted Davix H2I.
const DefaultBaseURL = "https://app.h2i.davixlabs.io"

const schemaMajor = 1

// Params are the parameters of a call, by the names the API uses.
type Params map[string]any

// Client calls the Davix H2I API. Make one with New; it is safe to use from several goroutines.
type Client struct {
	apiKey             string
	base               *url.URL
	baseURL            string
	httpClient         *http.Client
	timeout            time.Duration
	maxRetries         int
	maxRetryDelay      time.Duration
	bearer             bool
	autoIdempotencyKey bool
	validate           bool
	allowInsecure      bool
	userAgent          string

	mu   sync.RWMutex
	live map[string]any
}

// Option changes how a Client works.
type Option func(*Client)

// WithBaseURL points the client at another Davix H2I installation.
func WithBaseURL(baseURL string) Option { return func(c *Client) { c.baseURL = baseURL } }

// WithTimeout sets the time one attempt may take (default 60 seconds; 0 = no limit).
func WithTimeout(d time.Duration) Option { return func(c *Client) { c.timeout = d } }

// WithMaxRetries sets how often a failure that is safe to repeat is retried (default 2).
func WithMaxRetries(n int) Option { return func(c *Client) { c.maxRetries = n } }

// WithMaxRetryDelay caps the wait before a retry (default 30 seconds).
func WithMaxRetryDelay(d time.Duration) Option { return func(c *Client) { c.maxRetryDelay = d } }

// WithBearerAuth sends the key as "Authorization: Bearer" instead of "X-Api-Key".
func WithBearerAuth() Option { return func(c *Client) { c.bearer = true } }

// WithoutAutoIdempotencyKey stops the client from making one Idempotency-Key per call.
func WithoutAutoIdempotencyKey() Option { return func(c *Client) { c.autoIdempotencyKey = false } }

// WithValidation checks parameters before sending them (the server always checks too).
func WithValidation() Option { return func(c *Client) { c.validate = true } }

// WithInsecureHTTP permits plain http:// to hosts other than this computer. Not recommended.
func WithInsecureHTTP() Option { return func(c *Client) { c.allowInsecure = true } }

// WithHTTPClient uses your own http.Client (proxies, tests). Redirects are refused whatever it says.
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.httpClient = h } }

var lineBreaks = regexp.MustCompile(`[\r\n]`)

// New makes a client. The key is only ever sent as a header.
func New(apiKey string, options ...Option) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, configError("an API key is required.")
	}
	if lineBreaks.MatchString(apiKey) {
		return nil, configError("the API key contains invalid characters.")
	}
	c := &Client{apiKey: strings.TrimSpace(apiKey), baseURL: DefaultBaseURL, timeout: 60 * time.Second, maxRetries: 2, maxRetryDelay: 30 * time.Second, autoIdempotencyKey: true, userAgent: "davix-h2i-go/" + Version}
	for _, option := range options {
		option(c)
	}
	base, err := url.Parse(c.baseURL)
	if err != nil || base.Hostname() == "" {
		return nil, configError("the base URL is not a valid URL.")
	}
	host := strings.ToLower(base.Hostname())
	local := host == "localhost" || host == "127.0.0.1" || host == "::1" || strings.HasSuffix(host, ".localhost")
	if !(base.Scheme == "https" || (base.Scheme == "http" && (local || c.allowInsecure))) {
		return nil, configError("the base URL must use https:// (http:// is only allowed for localhost, or with WithInsecureHTTP).")
	}
	if base.User != nil {
		return nil, configError("credentials in the base URL are not allowed.")
	}
	c.base = base
	c.baseURL = strings.TrimRight(base.Scheme+"://"+base.Host+base.EscapedPath(), "/")
	own := http.Client{}
	if c.httpClient != nil {
		own = *c.httpClient
	}
	own.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	c.httpClient = &own
	return c, nil
}

// String never shows the key.
func (c *Client) String() string { return "h2i.Client(" + c.baseURL + ")" }

// Format keeps %v, %+v and %#v from printing the key.
func (c *Client) Format(state fmt.State, _ rune) { fmt.Fprint(state, c.String()) }

// BaseURL is the address this client talks to.
func (c *Client) BaseURL() string { return c.baseURL }

func port(u *url.URL) string {
	if p := u.Port(); p != "" {
		return p
	}
	if u.Scheme == "https" {
		return "443"
	}
	return "80"
}

func (c *Client) sameOrigin(u *url.URL) bool {
	return u.Scheme == c.base.Scheme && strings.EqualFold(u.Hostname(), c.base.Hostname()) && port(u) == port(c.base)
}
