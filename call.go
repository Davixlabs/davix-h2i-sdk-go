package h2i

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type callSettings struct {
	idempotencyKey string
	headers        map[string]string
	timeout        time.Duration
	retries        int
	validate       bool
	strict         bool
}

// CallOption changes one call.
type CallOption func(*callSettings)

// IdempotencyKey sends your own key, so repeating the call never bills twice.
func IdempotencyKey(key string) CallOption { return func(s *callSettings) { s.idempotencyKey = key } }

// Header adds a request header. The authentication headers cannot be replaced.
func Header(name, value string) CallOption {
	return func(s *callSettings) { s.headers[name] = value }
}

// Timeout sets the time one attempt of this call may take.
func Timeout(d time.Duration) CallOption { return func(s *callSettings) { s.timeout = d } }

// MaxRetries sets the retries of this call.
func MaxRetries(n int) CallOption { return func(s *callSettings) { s.retries = n } }

// NoRetry sends this call once.
func NoRetry() CallOption { return MaxRetries(0) }

// Validate checks the parameters of this call before sending.
func Validate() CallOption { return func(s *callSettings) { s.validate = true } }

// Strict refuses parameter names this SDK version does not know.
func Strict() CallOption { return func(s *callSettings) { s.strict = true } }

func (c *Client) settings(options []CallOption) *callSettings {
	s := &callSettings{headers: map[string]string{}, timeout: c.timeout, retries: c.maxRetries, validate: c.validate}
	for _, option := range options {
		option(s)
	}
	return s
}

// Call calls an endpoint by its id, for example "images.resize". The typed methods use it.
func (c *Client) Call(ctx context.Context, id string, params Params, options ...CallOption) (*Response, error) {
	s := c.settings(options)
	schema, err := c.Schema(id)
	if err != nil {
		return nil, err
	}
	if s.validate {
		if result := schema.Validate(params); !result.Valid {
			messages := []string{}
			for _, problem := range result.Errors {
				messages = append(messages, problem.Message)
			}
			return nil, &Error{Kind: KindConfig, Code: "sdk_validation_failed", Message: id + ": invalid parameters: " + strings.Join(messages, " ")}
		}
	}
	pathValues, query, body := map[string]any{}, map[string]any{}, map[string]any{}
	headers := map[string]string{}
	for name, value := range params { // names the contract does not list (a newer server) go in the body
		field, known := schema.Fields[name]
		location := asString(field["location"])
		if !known && s.strict {
			return nil, configError(fmt.Sprintf("%s: unknown parameter %q.", id, name))
		}
		if location == "header" && asBool(field["standard"]) {
			continue
		}
		switch {
		case location == "path":
			pathValues[name] = value
		case value == nil:
		case location == "query":
			query[name] = value
		case location == "header":
			headers[name] = fmt.Sprint(value)
		default:
			body[name] = value
		}
	}
	path, err := expandPath(schema.Path, pathValues)
	if err != nil {
		return nil, err
	}
	request := asMap(schema.endpoint["request"])
	out := &outgoing{method: schema.Method, path: path, query: query, headers: headers, eligible: schema.Method == "POST" && schema.Idempotent()}
	if asString(request["contentType"]) == "multipart/form-data" {
		if out.body, out.contentType, err = buildForm(formFields(request), body); err != nil {
			return nil, err
		}
	} else if len(body) > 0 {
		text, err := jsonText(body)
		if err != nil {
			return nil, err
		}
		out.body, out.contentType = []byte(text), "application/json"
	}
	return c.send(ctx, out, s)
}

func formFields(request map[string]any) []any {
	fields := []any{}
	for _, f := range asList(request["fields"]) {
		if asString(asMap(f)["location"]) == "form" {
			fields = append(fields, f)
		}
	}
	return fields
}

// GenericRequest is what Request sends. Set JSON or Form, not both.
type GenericRequest struct {
	Query map[string]any
	JSON  any
	Form  Params
}

// Request is for endpoints this version does not know yet. Only the public API (/v1/...) can be reached.
func (c *Client) Request(ctx context.Context, method, path string, input GenericRequest, options ...CallOption) (*Response, error) {
	s := c.settings(options)
	contract := c.activeContract()
	method = strings.ToUpper(method)
	switch method {
	case "GET", "POST", "PUT", "PATCH", "DELETE":
	default:
		return nil, configError("request: unsupported method " + method + ".")
	}
	if err := assertPublicPath(path, asMap(contract["requestPolicy"])); err != nil {
		return nil, err
	}
	var endpoint map[string]any
	for _, item := range asList(contract["endpoints"]) {
		e := asMap(item)
		if asString(e["method"]) == method && matchTemplate(asString(e["path"]), path) {
			endpoint = e
			break
		}
	}
	if input.JSON != nil && input.Form != nil {
		return nil, configError("request: set either JSON or Form, not both.")
	}
	out := &outgoing{method: method, path: path, query: input.Query, headers: map[string]string{}, eligible: method == "POST" && asBool(asMap(endpoint["idempotency"])["supported"])}
	if input.JSON != nil {
		text, err := jsonText(input.JSON)
		if err != nil {
			return nil, err
		}
		out.body, out.contentType = []byte(text), "application/json"
	} else if input.Form != nil {
		var fields []any
		if endpoint != nil {
			fields = formFields(asMap(endpoint["request"]))
		}
		var err error
		if out.body, out.contentType, err = buildForm(fields, input.Form); err != nil {
			return nil, err
		}
	}
	return c.send(ctx, out, s)
}
