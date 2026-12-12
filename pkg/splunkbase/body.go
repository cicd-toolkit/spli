package splunkbase

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"mime/multipart"
	"os"
	"path/filepath"
	"slices"
)

// encodeBody renders the body fields the way the endpoint expects them and
// returns the matching Content-Type. Endpoints without a body return nil.
func encodeBody(ep Endpoint, fields map[string]any) (io.Reader, string, error) {
	switch ep.Encoding {
	case JSONBody:
		if fields == nil {
			fields = map[string]any{}
		}
		data, err := json.Marshal(fields)
		if err != nil {
			return nil, "", fmt.Errorf("encoding request body: %w", err)
		}
		return bytes.NewReader(data), "application/json", nil
	case Multipart:
		return encodeMultipart(ep, fields)
	default:
		if len(fields) > 0 {
			return nil, "", fmt.Errorf("%s %s takes no request body", ep.Method, ep.Path)
		}
		return nil, "", nil
	}
}

// encodeMultipart writes each field as a form part: File fields carry the
// file's content, lists repeat the field once per value.
func encodeMultipart(ep Endpoint, fields map[string]any) (io.Reader, string, error) {
	files := map[string]bool{}
	for _, p := range ep.Body {
		files[p.Name] = p.Type == File
	}

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		value := fields[name]
		if files[name] {
			if err := writeFilePart(w, name, fmt.Sprint(value)); err != nil {
				return nil, "", err
			}
			continue
		}
		for _, v := range formValues(value) {
			if err := w.WriteField(name, v); err != nil {
				return nil, "", err
			}
		}
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return &buf, w.FormDataContentType(), nil
}

func writeFilePart(w *multipart.Writer, field, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("field %s: %w", field, err)
	}
	defer file.Close()

	part, err := w.CreateFormFile(field, filepath.Base(path))
	if err != nil {
		return err
	}
	if _, err := io.Copy(part, file); err != nil {
		return fmt.Errorf("field %s: reading %s: %w", field, path, err)
	}
	return nil
}

// formValues renders a body value as the text of one or more form fields.
func formValues(v any) []string {
	switch v := v.(type) {
	case []string:
		return v
	case []int:
		out := make([]string, len(v))
		for i, n := range v {
			out[i] = fmt.Sprint(n)
		}
		return out
	case []any:
		out := make([]string, len(v))
		for i, item := range v {
			out[i] = formScalar(item)
		}
		return out
	default:
		return []string{formScalar(v)}
	}
}

func formScalar(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case json.RawMessage:
		return string(v)
	case map[string]any:
		data, _ := json.Marshal(v) // values decoded from JSON always re-encode
		return string(data)
	default:
		return fmt.Sprint(v)
	}
}
