package h2i

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// What keeps the generic Request inside the public API: only /v1/... and the public OpenAPI documents.

var (
	forbiddenChars = regexp.MustCompile(`[\x00-\x20\x7f\\]`)
	schemeStart    = regexp.MustCompile(`(?i)^/[a-z][a-z0-9+.-]*:`)
	traversal      = regexp.MustCompile(`(^|/)\.\.?(/|$)`)
	placeholder    = regexp.MustCompile(`\{([A-Za-z0-9_]+)\}`)
)

func assertPublicPath(path string, policy map[string]any) error {
	refuse := func(why string) error { return configError("request: " + why) }
	if path == "" {
		return refuse("path must be a non-empty string.")
	}
	if forbiddenChars.MatchString(path) {
		return refuse("path contains forbidden characters.")
	}
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
		return refuse(`path must be a site-relative path starting with a single "/"; absolute URLs are not allowed.`)
	}
	if strings.Contains(path, "://") || schemeStart.MatchString(path) {
		return refuse("absolute URLs are not allowed.")
	}
	if strings.ContainsAny(path, "?#") {
		return refuse("put the query string in Query, not in the path.")
	}
	decoded, err := url.PathUnescape(path)
	if err != nil {
		return refuse("path is not valid percent-encoding.")
	}
	twice, err := url.PathUnescape(decoded) // a second decode catches double-encoded traversal (%252e%252e)
	if err != nil {
		twice = decoded
	}
	for _, candidate := range []string{path, decoded, twice} {
		if traversal.MatchString(candidate) {
			return refuse("path traversal is not allowed.")
		}
		if len(candidate) > 1 && strings.Contains(candidate[1:], "//") {
			return refuse("empty path segments are not allowed.")
		}
		lower := strings.ToLower(candidate)
		for _, item := range asList(policy["blockedPrefixes"]) {
			prefix := asString(item)
			if lower == prefix || strings.HasPrefix(lower, prefix+"/") {
				return refuse(prefix + " is not part of the public API and cannot be called through this SDK.")
			}
		}
	}
	for _, item := range asList(policy["extraAllowedPaths"]) {
		if asString(item) == path {
			return nil
		}
	}
	pattern := asString(policy["allowedPathPattern"])
	if pattern == "" {
		pattern = "^/v1/"
	}
	allowed, err := regexp.Compile(pattern)
	if err != nil || !allowed.MatchString(path) || !(strings.HasPrefix(path, "/v1/") || strings.HasPrefix(path, "/openapi/")) {
		return refuse("only public API paths under /v1/ (and the /openapi/ documents) are allowed.")
	}
	return nil
}

// A value can never add a path separator or a traversal: "/" and "." are encoded.
func encodeSegment(value string) string {
	const safe = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_!~*'()"
	var out strings.Builder
	for _, b := range []byte(value) {
		if strings.IndexByte(safe, b) >= 0 {
			out.WriteByte(b)
		} else {
			fmt.Fprintf(&out, "%%%02X", b)
		}
	}
	return out.String()
}

func expandPath(template string, values map[string]any) (string, error) {
	var failure error
	result := placeholder.ReplaceAllStringFunc(template, func(match string) string {
		name := match[1 : len(match)-1]
		value, ok := values[name]
		if !ok || value == nil || fmt.Sprint(value) == "" {
			failure = configError(fmt.Sprintf("missing required path parameter %q.", name))
			return ""
		}
		return encodeSegment(fmt.Sprint(value))
	})
	return result, failure
}

func matchTemplate(template, concrete string) bool {
	parts := placeholder.Split(template, -1)
	for i, part := range parts {
		parts[i] = regexp.QuoteMeta(part)
	}
	return regexp.MustCompile("^" + strings.Join(parts, "[^/]+") + "$").MatchString(concrete)
}
