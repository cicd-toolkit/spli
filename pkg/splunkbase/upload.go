package splunkbase

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

const (
	// A validation poll waits on the server for up to 25 seconds, so these
	// bound the wait at about a quarter of an hour.
	validationPolls = 40
	validationPause = 2 * time.Second
)

// Validation is the outcome of validating an uploaded package.
type Validation struct {
	Result   string   // "Pass" or "Fail"; anything else means still running
	Failures []string // why the package was rejected
	Raw      []byte   // the API's reply, for printing
}

// Done reports whether validation has finished.
func (v Validation) Done() bool { return v.Passed() || strings.EqualFold(v.Result, "Fail") }

// Passed reports whether the package was accepted.
func (v Validation) Passed() bool { return strings.EqualFold(v.Result, "Pass") }

// UploadPackage uploads the app package at path as a new package of an app
// and returns the ID of that package, to pass to WaitForValidation. The app
// must exist; a draft will do.
//
// The package goes straight to the storage the API designates, not through the
// API itself: the API hands out a one-time upload form and is then told where
// the file landed.
func (c *Client) UploadPackage(ctx context.Context, appID, path string) (string, error) {
	presign, ok := Lookup("", "presigned-url")
	if !ok {
		return "", fmt.Errorf("the presigned-url endpoint is not in the catalogue")
	}
	register, ok := Lookup("app", "upload")
	if !ok {
		return "", fmt.Errorf("the app upload endpoint is not in the catalogue")
	}
	filename := filepath.Base(path)

	resp, err := c.Call(ctx, presign, Request{Body: map[string]any{"filename": filename}})
	if err != nil {
		return "", fmt.Errorf("requesting an upload URL: %w", err)
	}
	var form struct {
		URL    string            `json:"url"`
		Fields map[string]string `json:"fields"`
	}
	if err := json.Unmarshal(resp.Body, &form); err != nil || form.URL == "" || form.Fields["key"] == "" {
		return "", fmt.Errorf("requesting an upload URL: unexpected reply %.200q", resp.Body)
	}
	if err := postToStorage(ctx, form.URL, form.Fields, path); err != nil {
		return "", err
	}

	resp, err = c.Call(ctx, register, Request{
		PathArgs: []string{appID},
		Body:     map[string]any{"filename": filename, "s3_key": form.Fields["key"]},
	})
	if err != nil {
		return "", fmt.Errorf("registering the uploaded package: %w", err)
	}
	var pkg struct {
		ID json.Number `json:"id"`
	}
	if err := json.Unmarshal(resp.Body, &pkg); err != nil || pkg.ID == "" {
		return "", fmt.Errorf("registering the uploaded package: unexpected reply %.200q", resp.Body)
	}
	return pkg.ID.String(), nil
}

// postToStorage sends the package with the form fields the API issued. It
// uses a plain client so that no Splunkbase session reaches the storage host.
func postToStorage(ctx context.Context, target string, fields map[string]string, path string) error {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for name, value := range fields {
		if err := w.WriteField(name, value); err != nil {
			return err
		}
	}
	// The storage ignores every field that follows the file.
	if err := writeFilePart(w, "file", path); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, &buf)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("uploading the package: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusMultipleChoices {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 500))
		return fmt.Errorf("uploading the package: %s: %s", resp.Status, strings.TrimSpace(string(detail)))
	}
	return nil
}

// PackageValidation returns the current validation state of a package. The
// API holds the request for a while when validation is still running.
func (c *Client) PackageValidation(ctx context.Context, packageID string) (Validation, error) {
	ep, ok := Lookup("package", "validation")
	if !ok {
		return Validation{}, fmt.Errorf("the package validation endpoint is not in the catalogue")
	}
	resp, err := c.Call(ctx, ep, Request{PathArgs: []string{packageID}})
	if err != nil {
		return Validation{}, err
	}
	var reply struct {
		Result  string `json:"result"`
		Details struct {
			Failures []string `json:"failures"`
		} `json:"details"`
	}
	_ = json.Unmarshal(resp.Body, &reply) // an unreadable reply counts as still running
	return Validation{Result: reply.Result, Failures: reply.Details.Failures, Raw: resp.Body}, nil
}

// WaitForValidation polls until the package has passed or failed validation.
func (c *Client) WaitForValidation(ctx context.Context, packageID string) (Validation, error) {
	for attempt := range validationPolls {
		if attempt > 0 {
			if err := c.sleep(ctx, validationPause); err != nil {
				return Validation{}, err
			}
		}
		validation, err := c.PackageValidation(ctx, packageID)
		if err != nil || validation.Done() {
			return validation, err
		}
	}
	return Validation{}, fmt.Errorf("package %s was still being validated after %d checks", packageID, validationPolls)
}

// sleepContext waits for d, or less if ctx ends first.
func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
