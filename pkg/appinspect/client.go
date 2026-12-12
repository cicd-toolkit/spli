// Package appinspect is a client for the Splunk AppInspect API.
//
// The API flow is: Login, Submit an app package, WaitForResult, then fetch the
// report with HTMLReport or JSONReport. Run ties those steps together.
package appinspect

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"
)

const (
	defaultLoginURL = "https://api.splunk.com/2.0/rest/login/splunk"
	defaultBaseURL  = "https://appinspect.splunk.com/v1/app"

	// StatusSuccess is the validation status reported once a report is ready.
	StatusSuccess = "SUCCESS"
	// StatusError is the status of a validation AppInspect could not carry out.
	StatusError = "ERROR"
)

// Client talks to the Splunk AppInspect API.
type Client struct {
	http     *http.Client
	loginURL string
	baseURL  string
	token    string

	logf   func(format string, args ...any) // progress
	debugf func(format string, args ...any) // details of the progress
	sleep  func(ctx context.Context, d time.Duration) error

	request policy // login and report downloads
	poll    policy // validation status polling
}

// Option customises a Client.
type Option func(*Client)

// WithLogf sets the function used to report progress. The default discards it.
func WithLogf(logf func(format string, args ...any)) Option {
	return func(c *Client) { c.logf = logf }
}

// WithDebugf sets the function used to report the details of the progress,
// such as every status check. The default discards them.
func WithDebugf(debugf func(format string, args ...any)) Option {
	return func(c *Client) { c.debugf = debugf }
}

// WithEndpoints overrides the login URL and the AppInspect base URL.
func WithEndpoints(loginURL, baseURL string) Option {
	return func(c *Client) {
		c.loginURL = loginURL
		c.baseURL = baseURL
	}
}

// New returns a Client for the public Splunk AppInspect API.
func New(opts ...Option) *Client {
	// Give up on a server that accepts a request and then never answers.
	// The limit starts once the request is sent, so large uploads are safe.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 2 * time.Minute

	c := &Client{
		http:     &http.Client{Transport: transport},
		loginURL: defaultLoginURL,
		baseURL:  defaultBaseURL,
		logf:     func(string, ...any) {},
		debugf:   func(string, ...any) {},
		sleep:    sleep,
		request:  policy{attempts: 3, delay: backoff},
		// About forty minutes: six checks while the delay grows, then two a minute.
		poll: policy{attempts: 84, delay: pollDelay},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Login exchanges Splunk credentials for the token used by all other calls.
func (c *Client) Login(ctx context.Context, username, password string) error {
	body, err := c.do(ctx, c.request, func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.loginURL, nil)
		if err != nil {
			return nil, err
		}
		req.SetBasicAuth(username, password)
		return req, nil
	})
	// The login answers 400, not 401, to credentials it does not accept.
	if statusErr, ok := errors.AsType[*APIError](err); ok && statusErr.Code == http.StatusBadRequest {
		return fmt.Errorf("%w: %s", ErrUnauthorized, statusErr.Message)
	}
	if err != nil {
		return err
	}

	var reply struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &reply); err != nil {
		return fmt.Errorf("parsing login response: %w", err)
	}
	if reply.Data.Token == "" {
		return errors.New("login response contained no token")
	}
	c.token = reply.Data.Token
	return nil
}

// Submit uploads the app package for validation and returns the request ID.
// The upload is attempted once: the package is not re-sent on failure.
func (c *Client) Submit(ctx context.Context, appPath string, tags Tags) (string, error) {
	form, contentType, err := packageForm(appPath, tags.form())
	if err != nil {
		return "", err
	}
	body, err := c.do(ctx, once, func() (*http.Request, error) {
		req, err := c.authorized(ctx, http.MethodPost, "/validate", bytes.NewReader(form))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", contentType)
		return req, nil
	})
	if err != nil {
		return "", err
	}

	var reply struct {
		RequestID string `json:"request_id"`
	}
	if err := json.Unmarshal(body, &reply); err != nil {
		return "", fmt.Errorf("parsing validate response: %w", err)
	}
	if reply.RequestID == "" {
		return "", errors.New("validate response contained no request_id")
	}
	return reply.RequestID, nil
}

// WaitForResult checks the validation status until it is StatusSuccess. It
// fails as soon as AppInspect reports that it could not validate the package.
func (c *Client) WaitForResult(ctx context.Context, requestID string) (*Status, error) {
	var status Status
	for n := range c.poll.attempts {
		if n > 0 {
			wait := c.poll.delay(n)
			c.debugf("Validation is %s; checking again in %s", status.Status, wait)
			if err := c.sleep(ctx, wait); err != nil {
				return nil, err
			}
		}

		body, err := c.do(ctx, c.request, func() (*http.Request, error) {
			return c.authorized(ctx, http.MethodGet, "/validate/status/"+requestID, nil)
		})
		if err != nil {
			return nil, err
		}
		status = Status{Raw: body}
		if err := json.Unmarshal(body, &status); err != nil {
			return nil, fmt.Errorf("parsing status response: %w", err)
		}
		switch status.Status {
		case StatusSuccess:
			return &status, nil
		case StatusError:
			return nil, fmt.Errorf("AppInspect could not validate the package: status %s", StatusError)
		}
	}
	return nil, fmt.Errorf("the validation was still %s after %d checks", status.Status, c.poll.attempts)
}

// HTMLReport downloads the validation report as HTML.
func (c *Client) HTMLReport(ctx context.Context, requestID string) ([]byte, error) {
	return c.report(ctx, requestID, "text/html")
}

// JSONReport downloads and decodes the validation report.
func (c *Client) JSONReport(ctx context.Context, requestID string) (*Report, error) {
	body, err := c.report(ctx, requestID, "application/json")
	if err != nil {
		return nil, err
	}
	var report Report
	if err := json.Unmarshal(body, &report); err != nil {
		return nil, fmt.Errorf("parsing JSON report: %w", err)
	}
	return &report, nil
}

// report fetches the report in the format selected by contentType. AppInspect
// picks the report format from the request's Content-Type header.
func (c *Client) report(ctx context.Context, requestID, contentType string) ([]byte, error) {
	return c.do(ctx, c.request, func() (*http.Request, error) {
		req, err := c.authorized(ctx, http.MethodGet, "/report/"+requestID, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", contentType)
		return req, nil
	})
}

// authorized builds a request to the AppInspect API carrying the login token.
func (c *Client) authorized(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "bearer "+c.token)
	return req, nil
}

// packageForm encodes the app package and the validation fields as a
// multipart form.
func packageForm(appPath string, fields map[string]string) ([]byte, string, error) {
	file, err := os.Open(appPath)
	if err != nil {
		return nil, "", fmt.Errorf("opening app package: %w", err)
	}
	defer file.Close()

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		if err := w.WriteField(name, fields[name]); err != nil {
			return nil, "", err
		}
	}
	part, err := w.CreateFormFile("app_package", filepath.Base(appPath))
	if err != nil {
		return nil, "", err
	}
	if _, err := io.Copy(part, file); err != nil {
		return nil, "", fmt.Errorf("reading app package: %w", err)
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), w.FormDataContentType(), nil
}
