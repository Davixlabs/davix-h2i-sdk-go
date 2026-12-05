package h2i

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

// Schema is the read-only description of one endpoint. Fields holds each field as the contract writes it.
type Schema struct {
	ID, Method, Path string
	Fields           map[string]map[string]any
	order            []string
	endpoint         map[string]any
}

// Problem is one finding of Validate.
type Problem struct{ Path, Rule, Message string }

// Validation is advisory: what the server would reject is an error, what it would clamp or replace is a warning.
type Validation struct {
	Valid            bool
	Errors, Warnings []Problem
}

func newSchema(endpoint map[string]any) *Schema {
	s := &Schema{ID: asString(endpoint["id"]), Method: asString(endpoint["method"]), Path: asString(endpoint["path"]), Fields: map[string]map[string]any{}, endpoint: endpoint}
	for _, item := range asList(asMap(endpoint["request"])["fields"]) {
		name := asString(asMap(item)["name"])
		s.Fields[name] = asMap(item)
		s.order = append(s.order, name)
	}
	return s
}

// Idempotent says whether the endpoint honours an Idempotency-Key.
func (s *Schema) Idempotent() bool { return asBool(asMap(s.endpoint["idempotency"])["supported"]) }

// Validate checks parameters without sending them.
func (s *Schema) Validate(params Params) Validation {
	v := &Validation{Errors: []Problem{}, Warnings: []Problem{}}
	for _, name := range s.order {
		field := s.Fields[name]
		if asBool(field["standard"]) && asString(field["location"]) == "header" {
			continue
		}
		value, given := params[name]
		v.check(field, value, given, name)
	}
	v.Valid = len(v.Errors) == 0
	return *v
}

func oneOf(list []any, value string) bool {
	for _, item := range list {
		if text, ok := item.(string); ok && text == value {
			return true
		}
		if number, ok := item.(float64); ok && strconv.FormatFloat(number, 'f', -1, 64) == value {
			return true
		}
	}
	return false
}

func toNumber(value any) (float64, bool) {
	r := reflect.ValueOf(value)
	var n float64
	switch r.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n = float64(r.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n = float64(r.Uint())
	case reflect.Float32, reflect.Float64:
		n = r.Float()
	case reflect.String:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(r.String()), 64)
		if err != nil {
			return 0, false
		}
		n = parsed
	default:
		return 0, false
	}
	return n, !math.IsNaN(n) && !math.IsInf(n, 0)
}

func (v *Validation) check(field map[string]any, value any, given bool, path string) {
	add := func(list *[]Problem, rule, message string) {
		*list = append(*list, Problem{path, rule, path + " " + message})
	}
	if value == nil {
		if asBool(field["required"]) && !given {
			add(&v.Errors, "required", "is required.")
		} else if given && asBool(field["required"]) && !asBool(field["nullable"]) {
			add(&v.Errors, "nullable", "must not be null.")
		}
		return
	}
	behavior := asMap(field["behavior"])
	ranges, invalid := &v.Errors, &v.Errors
	switch asString(behavior["onOutOfRange"]) {
	case "clamp", "fallback", "passthrough":
		ranges = &v.Warnings
	}
	switch asString(behavior["onInvalid"]) {
	case "ignore", "fallback", "normalize", "passthrough":
		invalid = &v.Warnings
	}
	limit := func(list *[]Problem, rule string, have float64, bad func(a, b float64) bool, words string) {
		if want, ok := field[rule].(float64); ok && bad(have, want) {
			add(list, rule, fmt.Sprintf("%s %v.", words, want))
		}
	}
	below := func(a, b float64) bool { return a < b }
	above := func(a, b float64) bool { return a > b }
	enum := asList(field["enum"])
	kind := asString(field["type"])
	switch kind {
	case "string":
		text, ok := value.(string)
		if !ok {
			add(invalid, "type", "must be a string.")
			return
		}
		limit(ranges, "minLength", float64(len([]rune(text))), below, "must be at least")
		limit(ranges, "maxLength", float64(len([]rune(text))), above, "must be at most")
		if pattern := asString(field["pattern"]); pattern != "" {
			if re, err := regexp.Compile(pattern); err == nil && !re.MatchString(text) { // a JavaScript-only pattern is left to the server
				add(invalid, "pattern", "has an invalid format.")
			}
		}
		if len(enum) > 0 && !oneOf(enum, text) && !oneOf(enum, strings.ToLower(text)) {
			add(invalid, "enum", "is not one of the allowed values.")
		}
	case "integer", "number":
		n, ok := toNumber(value)
		if !ok {
			add(invalid, "type", "must be a number.")
			return
		}
		if kind == "integer" && n != math.Trunc(n) {
			add(invalid, "type", "must be an integer.")
			return
		}
		if len(enum) > 0 && !oneOf(enum, strconv.FormatFloat(n, 'f', -1, 64)) {
			add(invalid, "enum", "is not one of the allowed values.")
		}
		limit(ranges, "minimum", n, below, "must be >=")
		limit(ranges, "maximum", n, above, "must be <=")
		limit(ranges, "exclusiveMinimum", n, func(a, b float64) bool { return a <= b }, "must be >")
		limit(ranges, "exclusiveMaximum", n, func(a, b float64) bool { return a >= b }, "must be <")
	case "boolean":
		if _, ok := value.(bool); !ok && value != "true" && value != "false" {
			add(invalid, "type", "must be a boolean.")
		}
	case "file":
		items, _ := listOf(value)
		limits := asMap(field["file"])
		if !asBool(limits["multiple"]) && len(items) > 1 {
			add(&v.Errors, "maxFiles", "accepts a single file.")
		}
		if want, ok := limits["minFiles"].(float64); ok && float64(len(items)) < want {
			add(&v.Errors, "minFiles", fmt.Sprintf("needs at least %v files.", want))
		}
		if want, ok := limits["maxFiles"].(float64); ok && float64(len(items)) > want {
			add(&v.Errors, "maxFiles", fmt.Sprintf("accepts at most %v files.", want))
		}
		for _, item := range items {
			if _, isText := item.(string); !isText && !isFileValue(item) {
				add(&v.Errors, "type", "must be a file path, []byte, an io.Reader or h2i.File.")
				break
			}
		}
	case "array", "object":
		if text, ok := value.(string); ok && asString(field["encoding"]) == "json-string" {
			var parsed any
			if json.Unmarshal([]byte(text), &parsed) != nil {
				add(invalid, "type", "must be JSON.")
				return
			}
			value = parsed
		}
		if kind == "array" {
			items, isList := listOf(value)
			if !isList {
				add(invalid, "type", "must be an array.")
				return
			}
			limit(ranges, "minItems", float64(len(items)), below, "needs at least")
			limit(ranges, "maxItems", float64(len(items)), above, "accepts at most")
			if of := asMap(field["items"]); of != nil {
				for i, item := range items {
					v.check(of, item, true, fmt.Sprintf("%s[%d]", path, i))
				}
			}
			return
		}
		object, ok := value.(map[string]any)
		if params, isParams := value.(Params); isParams {
			object, ok = params, true
		}
		if !ok {
			add(invalid, "type", "must be an object.")
			return
		}
		for _, property := range asList(field["properties"]) {
			name := asString(asMap(property)["name"])
			inner, present := object[name]
			v.check(asMap(property), inner, present, path+"."+name)
		}
	}
}
