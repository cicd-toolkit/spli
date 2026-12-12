package splunk

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Splunk Web serves its pages under a locale prefix.
const locale = "/en-GB"

var (
	cvalPattern        = regexp.MustCompile(`"cval":(\d+)`)
	formKeyPattern     = regexp.MustCompile(`name="splunk_form_key" value="([^"]+)"`)
	statePattern       = regexp.MustCompile(`name="state" value="([^"]+)"`)
	bumpPattern        = regexp.MustCompile(`Current version:\s*(\d+)`)
	uploadErrorPattern = regexp.MustCompile(`<li class="error">\s*([^<]+)`)
)

// Messages returns the system messages shown in Splunk Web.
func (c *Client) Messages(ctx context.Context) ([]byte, error) {
	if err := c.webLogin(ctx); err != nil {
		return nil, err
	}
	query := url.Values{
		"output_mode": {"json"},
		"sort_key":    {"timeCreated_epochSecs"},
		"sort_dir":    {"desc"},
		"count":       {"1000"},
	}
	return c.web(ctx, http.MethodGet, "/splunkd/__raw/services/messages?"+query.Encode(), nil, "")
}

// Refresh reloads the configuration of every refreshable endpoint, as the
// /debug/refresh page does, and returns the page's report.
func (c *Client) Refresh(ctx context.Context) (string, error) {
	report, err := c.submitForm(ctx, "/debug/refresh")
	return string(report), err
}

// Bump increments the static asset version, so that browsers reload cached
// JavaScript and CSS, and returns the new version.
func (c *Client) Bump(ctx context.Context) (string, error) {
	page, err := c.submitForm(ctx, "/_bump")
	if err != nil {
		return "", err
	}
	return extract(page, bumpPattern, "bumped version")
}

// UploadApp installs an app package (.tgz, .tar.gz, .spl, .zip) through the
// "Install app from file" page. With upgrade set, an installed app of the
// same name is overwritten.
func (c *Client) UploadApp(ctx context.Context, path string, upgrade bool) error {
	const page = "/manager/appinstall/_upload"
	if err := c.webLogin(ctx); err != nil {
		return err
	}
	form, err := c.web(ctx, http.MethodGet, page, nil, "")
	if err != nil {
		return err
	}
	formKey, err := extract(form, formKeyPattern, "form key")
	if err != nil {
		return err
	}
	state, err := extract(form, statePattern, "upload form state")
	if err != nil {
		return err
	}

	fields := map[string]string{"splunk_form_key": formKey, "state": state}
	if upgrade {
		fields["force"] = "1"
	}
	body, contentType, err := multipartFile("appfile", path, fields)
	if err != nil {
		return err
	}
	result, err := c.web(ctx, http.MethodPost, page, body, contentType)
	if err != nil {
		return err
	}
	// A rejected upload renders the form again with the reason in an error box.
	if msg := uploadError(result); msg != "" {
		return fmt.Errorf("splunk rejected %s: %s", filepath.Base(path), msg)
	}
	return nil
}

// submitForm loads a Splunk Web page and posts its form back, which is how
// the maintenance pages are triggered.
func (c *Client) submitForm(ctx context.Context, path string) ([]byte, error) {
	if err := c.webLogin(ctx); err != nil {
		return nil, err
	}
	page, err := c.web(ctx, http.MethodGet, path, nil, "")
	if err != nil {
		return nil, err
	}
	formKey, err := extract(page, formKeyPattern, "form key")
	if err != nil {
		return nil, err
	}
	form := url.Values{"splunk_form_key": {formKey}}
	return c.web(ctx, http.MethodPost, path, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
}

// webLogin opens a Splunk Web session; the cookies it sets authenticate
// every later request. It runs once per client.
func (c *Client) webLogin(ctx context.Context) error {
	if c.loggedIn {
		return nil
	}
	page, err := c.web(ctx, http.MethodGet, "/account/login", nil, "")
	if err != nil {
		return fmt.Errorf("splunk web login: %w", err)
	}
	cval, err := extract(page, cvalPattern, "login token")
	if err != nil {
		return fmt.Errorf("splunk web login: %w", err)
	}
	form := url.Values{
		"username":          {c.opts.Username},
		"password":          {c.opts.Password},
		"set_has_logged_in": {"false"},
		"cval":              {cval},
	}
	_, err = c.web(ctx, http.MethodPost, "/account/login", strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return fmt.Errorf("splunk web login: %w", err)
	}
	c.loggedIn = true
	return nil
}

// web sends a request to Splunk Web, relying on the session cookies.
func (c *Client) web(ctx context.Context, method, path string, body io.Reader, contentType string) ([]byte, error) {
	target := c.opts.WebProtocol + "://" + c.opts.Host + ":" + c.opts.WebPort + locale + path
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return c.send(req)
}

// extract returns the first capture of pattern in page.
func extract(page []byte, pattern *regexp.Regexp, what string) (string, error) {
	match := pattern.FindSubmatch(page)
	if match == nil {
		return "", fmt.Errorf("%s not found in the Splunk Web page", what)
	}
	return string(match[1]), nil
}

// multipartFile builds a multipart form holding fields and one file.
func multipartFile(fileField, path string, fields map[string]string) (io.Reader, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	defer file.Close()

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for name, value := range fields {
		if err := w.WriteField(name, value); err != nil {
			return nil, "", err
		}
	}
	part, err := w.CreateFormFile(fileField, filepath.Base(path))
	if err != nil {
		return nil, "", err
	}
	if _, err := io.Copy(part, file); err != nil {
		return nil, "", fmt.Errorf("reading %s: %w", path, err)
	}
	if err := w.Close(); err != nil {
		return nil, "", err
	}
	return &buf, w.FormDataContentType(), nil
}

// uploadError returns the reason Splunk Web gave for refusing an upload, or
// "" when the page reports none.
func uploadError(page []byte) string {
	match := uploadErrorPattern.FindSubmatch(page)
	if match == nil {
		return ""
	}
	return strings.TrimSpace(string(match[1]))
}
