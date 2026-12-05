package h2i

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/textproto"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

// File is a file made of bytes you already have: h2i.File{Data: b, Filename: "a.png"}.
type File struct {
	Data        []byte
	Filename    string
	ContentType string
}

// FilePath marks a value as a file on disk, also for fields this SDK version does not know.
type FilePath string

var contentTypes = map[string]string{
	".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".webp": "image/webp", ".gif": "image/gif", ".avif": "image/avif",
	".svg": "image/svg+xml", ".tif": "image/tiff", ".tiff": "image/tiff", ".pdf": "application/pdf", ".json": "application/json",
	".csv": "text/csv", ".xml": "application/xml", ".txt": "text/plain", ".md": "text/markdown", ".html": "text/html",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	".odt":  "application/vnd.oasis.opendocument.text", ".ods": "application/vnd.oasis.opendocument.spreadsheet",
	".odp": "application/vnd.oasis.opendocument.presentation", ".rtf": "application/rtf", ".epub": "application/epub+zip",
}

func contentTypeFor(filename string) string {
	if t, ok := contentTypes[strings.ToLower(filepath.Ext(filename))]; ok {
		return t
	}
	return "application/octet-stream"
}

func isFileValue(v any) bool {
	switch v.(type) {
	case File, *File, FilePath, []byte, io.Reader:
		return true
	}
	return false
}

// listOf returns the items of a slice (but not of []byte), else the value itself.
func listOf(v any) ([]any, bool) {
	if _, ok := v.([]byte); ok {
		return []any{v}, false
	}
	r := reflect.ValueOf(v)
	if r.Kind() != reflect.Slice {
		return []any{v}, false
	}
	items := make([]any, r.Len())
	for i := range items {
		items[i] = r.Index(i).Interface()
	}
	return items, true
}

func toFile(v any, fallback string) (File, error) {
	var out File
	readPath := func(path string) error {
		data, err := os.ReadFile(path)
		if err != nil {
			return configError(fmt.Sprintf("cannot read file %q: %v", path, err))
		}
		out.Data, out.Filename = data, filepath.Base(path)
		return nil
	}
	switch value := v.(type) {
	case File:
		out = value
	case *File:
		out = *value
	case []byte:
		out.Data = value
	case string:
		if err := readPath(value); err != nil {
			return out, err
		}
	case FilePath:
		if err := readPath(string(value)); err != nil {
			return out, err
		}
	case io.Reader:
		data, err := io.ReadAll(value)
		if err != nil {
			return out, configError("cannot read the file: " + err.Error())
		}
		out.Data = data
		if named, ok := value.(interface{ Name() string }); ok {
			out.Filename = filepath.Base(named.Name())
		}
	default:
		return out, configError("unsupported file value: use a path, []byte, an io.Reader or h2i.File.")
	}
	if out.Filename == "" {
		out.Filename = fallback
	}
	if out.ContentType == "" {
		out.ContentType = contentTypeFor(out.Filename)
	}
	return out, nil
}

// jsonText is compact JSON that leaves <, > and & as they are.
func jsonText(v any) (string, error) {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(v); err != nil {
		return "", configError("a value cannot be written as JSON: " + err.Error())
	}
	return strings.TrimSuffix(buffer.String(), "\n"), nil
}

// How the server expects a non-file value: booleans as true/false, objects and lists as compact JSON.
func toText(v any) (string, error) {
	switch reflect.ValueOf(v).Kind() {
	case reflect.Map, reflect.Slice, reflect.Struct:
		return jsonText(v)
	}
	return fmt.Sprint(v), nil
}

var quoteEscaper = strings.NewReplacer("\r", "%0D", "\n", "%0A", `"`, "%22")

// orderedNames: the contract's order first, then names the contract does not list, sorted. (Go maps have no order of their own.)
func orderedNames(fields []any, params map[string]any) []string {
	names := make([]string, 0, len(params))
	seen := map[string]bool{}
	for _, f := range fields {
		name := asString(asMap(f)["name"])
		if _, ok := params[name]; ok {
			names, seen[name] = append(names, name), true
		}
	}
	rest := []string{}
	for name := range params {
		if !seen[name] {
			rest = append(rest, name)
		}
	}
	sort.Strings(rest)
	return append(names, rest...)
}

// buildForm: fields are the endpoint's form fields, or nil for an endpoint this SDK does not know.
// A plain string is read from disk ONLY for a field the contract calls a file.
func buildForm(fields []any, params map[string]any) ([]byte, string, error) {
	known := map[string]map[string]any{}
	for _, f := range fields {
		known[asString(asMap(f)["name"])] = asMap(f)
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, name := range orderedNames(fields, params) {
		value := params[name]
		if value == nil {
			continue
		}
		items, isList := listOf(value)
		asFiles := false
		if field, ok := known[name]; ok {
			asFiles = asString(field["type"]) == "file"
		} else {
			asFiles = len(items) > 0
			for _, item := range items {
				asFiles = asFiles && isFileValue(item)
			}
		}
		if !asFiles {
			text, err := toText(value)
			if err != nil {
				return nil, "", err
			}
			if err := writer.WriteField(name, text); err != nil {
				return nil, "", configError(err.Error())
			}
			continue
		}
		for i, item := range items {
			fallback := name
			if isList && len(items) > 1 {
				fallback = fmt.Sprintf("%s-%d", name, i+1)
			}
			file, err := toFile(item, fallback)
			if err != nil {
				return nil, "", err
			}
			header := textproto.MIMEHeader{}
			header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, quoteEscaper.Replace(name), quoteEscaper.Replace(file.Filename)))
			header.Set("Content-Type", quoteEscaper.Replace(file.ContentType))
			part, err := writer.CreatePart(header)
			if err != nil {
				return nil, "", configError(err.Error())
			}
			if _, err := part.Write(file.Data); err != nil {
				return nil, "", configError(err.Error())
			}
		}
	}
	if err := writer.Close(); err != nil {
		return nil, "", configError(err.Error())
	}
	return body.Bytes(), writer.FormDataContentType(), nil
}
