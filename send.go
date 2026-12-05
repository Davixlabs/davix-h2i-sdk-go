package h2i

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	mathrand "math/rand"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type outgoing struct {
	method, path, contentType string
	query                     map[string]any
	headers                   map[string]string
	body                      []byte
	eligible                  bool
	withoutKey                bool
}

var (
	keyPattern     = regexp.MustCompile(`^[A-Za-z0-9._:-]{8,128}$`)
	outputPath     = regexp.MustCompile(`^/(render|image|pdf|ai|data|documents)/[^/\\]+$`)
	dotSegment     = regexp.MustCompile(`(?i)/(\.|%2e){1,2}(/|$)`)
	repeatableVerb = map[string]bool{"GET": true, "HEAD": true, "OPTIONS": true, "PUT": true, "DELETE": true}
)

func newKey() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("h2i-%d-%d", time.Now().UnixNano(), mathrand.Int63())
	}
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("h2i-%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// attempt sends once and returns status, headers and body.
func (c *Client) attempt(ctx context.Context, method, address string, headers map[string]string, body []byte, timeout time.Duration) (int, http.Header, []byte, error) {
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	request, err := http.NewRequestWithContext(ctx, method, address, reader)
	if err != nil {
		return 0, nil, nil, configError(err.Error())
	}
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	failed := func(err error) error {
		var timeoutError net.Error
		if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &timeoutError) && timeoutError.Timeout()) {
			return &Error{Kind: KindTimeout, Message: "the request timed out.", Cause: err}
		}
		return &Error{Kind: KindNetwork, Message: "network error: " + err.Error(), Cause: err}
	}
	response, err := c.httpClient.Do(request)
	if err != nil {
		return 0, nil, nil, failed(err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, nil, nil, failed(err)
	}
	if response.StatusCode >= 300 && response.StatusCode < 400 {
		return 0, nil, nil, &Error{Kind: KindNetwork, Message: fmt.Sprintf("network error: the server answered with a redirect (%d), which is refused.", response.StatusCode)}
	}
	return response.StatusCode, response.Header, data, nil
}

func parseBody(headers http.Header, data []byte) any {
	kind := headers.Get("Content-Type")
	switch {
	case strings.Contains(kind, "json"):
		var value any
		if json.Unmarshal(data, &value) != nil {
			return nil
		}
		return value
	case strings.HasPrefix(kind, "text/"):
		return string(data)
	case len(data) == 0:
		return nil
	}
	return data
}

func (c *Client) apiError(status int, body any, headers http.Header) *Error {
	whole := asMap(body)
	inner := asMap(whole["error"])
	code := first(asString(inner["code"]), asString(whole["code"]))
	var meta map[string]any
	if code != "" {
		for _, item := range asList(c.activeContract()["errors"]) {
			if asString(asMap(item)["code"]) == code {
				meta = asMap(item)
				break
			}
		}
	}
	e := &Error{
		Kind: kindFor(status, asString(meta["family"])), Code: code, Status: status, Hint: asString(inner["hint"]), Details: asMap(inner["details"]),
		Message:    first(asString(inner["message"]), asString(whole["message"]), fmt.Sprintf("the API answered HTTP %d", status)),
		RequestID:  first(headers.Get("Request-Id"), asString(whole["request_id"])),
		RenewalURL: asString(inner["renewal_url"]), Body: body,
	}
	if meta != nil {
		e.Retryable = asBool(meta["retryable"])
	} else {
		e.Retryable = status == 503 || status == 504
	}
	if seconds, err := strconv.ParseFloat(headers.Get("Retry-After"), 64); err == nil {
		e.RetryAfter, e.HasRetry = seconds, true
	} else if seconds, ok := e.Details["retry_after_seconds"].(float64); ok {
		e.RetryAfter, e.HasRetry = seconds, true
	}
	return e
}

func (c *Client) send(ctx context.Context, out *outgoing, s *callSettings) (*Response, error) {
	address := c.baseURL + out.path
	target, err := url.Parse(address)
	if err != nil || !c.sameOrigin(target) {
		return nil, configError("the address left the configured Davix H2I host.")
	}
	values := url.Values{}
	for name, value := range out.query {
		items, _ := listOf(value)
		for _, item := range items {
			if item != nil {
				values.Add(name, fmt.Sprint(item))
			}
		}
	}
	if len(values) > 0 {
		address += "?" + values.Encode()
	}
	headers := map[string]string{"accept": "application/json", "user-agent": c.userAgent}
	if !out.withoutKey {
		if c.bearer {
			headers["authorization"] = "Bearer " + c.apiKey
		} else {
			headers["x-api-key"] = c.apiKey
		}
	}
	for _, group := range []map[string]string{out.headers, s.headers} {
		for name, value := range group {
			lower := strings.ToLower(name)
			if lower == "x-api-key" || lower == "authorization" || lower == "host" {
				return nil, configError(fmt.Sprintf("header %q is managed by the SDK and cannot be overridden.", name))
			}
			headers[lower] = value
		}
	}
	if out.contentType != "" {
		headers["content-type"] = out.contentType
	}
	key := s.idempotencyKey
	if key != "" {
		if !keyPattern.MatchString(key) {
			return nil, configError("an idempotency key is 8-128 characters from [A-Za-z0-9._:-].")
		}
	} else if c.autoIdempotencyKey && out.eligible && s.retries > 0 {
		key = newKey() // one key per call, reused by every retry, so a retry never bills twice
	}
	if key != "" {
		headers["idempotency-key"] = key
	}
	safe := repeatableVerb[out.method] || key != "" // repeating cannot duplicate work
	for attempt := 1; ; attempt++ {
		status, answer, data, err := c.attempt(ctx, out.method, address, headers, out.body, s.timeout)
		if err != nil {
			if attempt <= s.retries && safe && ctx.Err() == nil {
				if err := c.wait(ctx, attempt, nil); err != nil {
					return nil, err
				}
				continue
			}
			return nil, err
		}
		body := parseBody(answer, data)
		if status >= 200 && status < 300 {
			return &Response{Status: status, Headers: answer, Data: body, RequestID: first(answer.Get("Request-Id"), asString(asMap(body)["request_id"])), IdempotencyKey: key, Attempts: attempt}, nil
		}
		failure := c.apiError(status, body, answer)
		again := (status == 429 && failure.Retryable) || ((status == 503 || status == 504) && failure.Retryable && safe)
		if attempt <= s.retries && again {
			var after *float64
			if failure.HasRetry {
				after = &failure.RetryAfter
			}
			if err := c.wait(ctx, attempt, after); err != nil {
				return nil, err
			}
			continue
		}
		return nil, failure
	}
}

func (c *Client) wait(ctx context.Context, attempt int, retryAfter *float64) error {
	seconds := mathrand.Float64() * math.Min(8, 0.5*math.Pow(2, float64(attempt-1)))
	if retryAfter != nil {
		seconds = math.Max(seconds, *retryAfter)
	}
	delay := time.Duration(seconds * float64(time.Second))
	if delay > c.maxRetryDelay {
		delay = c.maxRetryDelay
	}
	select {
	case <-ctx.Done():
		return &Error{Kind: KindNetwork, Message: "the call was cancelled.", Cause: ctx.Err()}
	case <-time.After(delay):
		return nil
	}
}

// Download fetches a signed result address of this server. The API key is NOT sent.
func (c *Client) Download(ctx context.Context, address string) ([]byte, error) {
	reference, err := url.Parse(address)
	if err != nil {
		return nil, configError("download: not a valid address.")
	}
	full := c.base.ResolveReference(reference)
	if !c.sameOrigin(full) {
		return nil, configError("download: refusing to fetch an address that is not on the configured Davix H2I host.")
	}
	written, _, _ := strings.Cut(address, "?")
	if !outputPath.MatchString(full.Path) || dotSegment.MatchString(written) {
		return nil, configError("download: not a Davix H2I output address.")
	}
	status, headers, data, err := c.attempt(ctx, "GET", full.String(), map[string]string{"user-agent": c.userAgent}, nil, c.timeout)
	if err != nil {
		return nil, err
	}
	if status >= 300 {
		return nil, c.apiError(status, parseBody(headers, data), headers)
	}
	return data, nil
}

// DownloadTo is Download into a file; missing folders are made.
func (c *Client) DownloadTo(ctx context.Context, address, destination string) error {
	data, err := c.Download(ctx, address)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return configError(err.Error())
	}
	return os.WriteFile(destination, data, 0o644)
}
