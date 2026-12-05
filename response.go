package h2i

import "net/http"

// Response is the answer to a successful call.
type Response struct {
	Status         int
	Headers        http.Header
	Data           any // parsed JSON (map[string]any, []any...), a string, or []byte
	RequestID      string
	IdempotencyKey string
	Attempts       int
}

// Map gives Data as a JSON object (nil when it is something else).
func (r *Response) Map() map[string]any { return asMap(r.Data) }

// Files lists every result object with a "url" (a signed download address) in the answer.
func (r *Response) Files() []map[string]any {
	found := []map[string]any{}
	var walk func(any)
	walk = func(v any) {
		switch value := v.(type) {
		case []any:
			for _, item := range value {
				walk(item)
			}
		case map[string]any:
			if _, ok := value["url"].(string); ok {
				found = append(found, value)
			}
			for _, item := range value {
				walk(item)
			}
		}
	}
	walk(r.Data)
	return found
}

// Accepted is true when the server accepted an async job (HTTP 202).
func (r *Response) Accepted() bool { return r.Status == 202 }

// JobID is the job of an async answer, else nil.
func (r *Response) JobID() any { return r.Map()["job_id"] }

func asMap(v any) map[string]any { m, _ := v.(map[string]any); return m }
func asList(v any) []any         { l, _ := v.([]any); return l }
func asString(v any) string      { s, _ := v.(string); return s }
func asBool(v any) bool          { b, _ := v.(bool); return b }

func first(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
