package splunkbase

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	// DefaultBaseURL is the public Splunkbase API host.
	DefaultBaseURL = "https://api.splunkbase.splunk.com"

	apiPrefix = "/api/v2"
	loginPath = "/api/account:login/"
	userAgent = "spli"
)

// Client calls the Splunkbase API. Without Login it sends anonymous requests,
// which is enough for the public endpoints.
type Client struct {
	http    *http.Client
	baseURL string
	token   string    // session token returned by Login
	expires time.Time // when the session opened by Login ends
	cookie  string    // raw Cookie header supplied by the caller

	sleep func(context.Context, time.Duration) error // pause between polls
}

// Option customises a Client.
type Option func(*Client)

// WithBaseURL points the client at another API host.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(baseURL, "/") }
}

// WithCookie sends a raw Cookie header (for example "sessionid=...") with
// every request, to reuse a session opened elsewhere, such as in a browser.
func WithCookie(cookie string) Option {
	return func(c *Client) { c.cookie = cookie }
}

// New returns a Client for the public Splunkbase API.
func New(opts ...Option) *Client {
	jar, _ := cookiejar.New(nil) // never fails with nil options
	c := &Client{
		baseURL: DefaultBaseURL,
		sleep:   sleepContext,
		http: &http.Client{
			Jar:     jar,
			Timeout: 2 * time.Minute,
			// Redirects are returned, not followed: the only documented one
			// leads to a CDN, which must not receive the session.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Login opens a session with a Splunk account. The session cookies are kept
// for later calls, as is the token the login response carries.
func (c *Client) Login(ctx context.Context, username, password string) error {
	form := url.Values{"username": {username}, "password": {password}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+loginPath, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.send(req)
	if err != nil {
		return fmt.Errorf("splunkbase login: %w", err)
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("splunkbase login: %w", newAPIError(resp))
	}

	// The response is an Atom feed whose <id> is the session token.
	var feed struct {
		ID string `xml:"id"`
	}
	_ = xml.Unmarshal(resp.Body, &feed) // cookies alone are a valid session
	c.token = strings.TrimSpace(feed.ID)
	c.expires = sessionExpiry(resp.Header, time.Now())

	if c.token == "" && len(c.cookies()) == 0 {
		return fmt.Errorf("splunkbase login: response carried neither a token nor a session cookie")
	}
	return nil
}

// Request holds the arguments of one endpoint call. Query and Body are keyed
// by Param name; values use the Go type documented on the ParamType. Keys
// that are not in the endpoint's catalogue entry are sent as they are.
type Request struct {
	PathArgs []string // one value per Endpoint.PathParams, in order
	Query    map[string]any
	Body     map[string]any
}

// Response is a successful (status below 400) reply.
type Response struct {
	StatusCode int
	Header     http.Header
	Body       []byte
}

// IsJSON reports whether the body is declared as JSON.
func (r *Response) IsJSON() bool {
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return mediaType == "application/json"
}

// Call sends the request for an endpoint. A status of 400 or above is
// returned as an *APIError.
func (c *Client) Call(ctx context.Context, ep Endpoint, in Request) (*Response, error) {
	target, err := c.url(ep, in)
	if err != nil {
		return nil, err
	}
	body, contentType, err := encodeBody(ep, in.Body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, ep.Method, target, body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("Accept", "application/json, */*;q=0.5")

	resp, err := c.send(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, newAPIError(resp)
	}
	return resp, nil
}

// Download saves a release package and returns the path it was written to.
// dest names the file; when empty, the package keeps its published file name
// and is written to the current directory. The request's Query may set "lead".
func (c *Client) Download(ctx context.Context, in Request, dest string) (string, error) {
	ep, ok := Lookup("release", "download")
	if !ok {
		return "", fmt.Errorf("release download endpoint is not in the catalogue")
	}
	resp, err := c.Call(ctx, ep, in)
	if err != nil {
		return "", err
	}
	location := resp.Header.Get("Location")
	if resp.StatusCode != http.StatusFound || location == "" {
		return "", fmt.Errorf("expected a redirect to the package, got status %d", resp.StatusCode)
	}

	// The package lives on a CDN: fetch it with a plain client so that no
	// Splunkbase session header or cookie leaves the API host.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, location, nil)
	if err != nil {
		return "", err
	}
	pkg, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer pkg.Body.Close()
	if pkg.StatusCode != http.StatusOK {
		return "", fmt.Errorf("downloading package: %s", pkg.Status)
	}

	if dest == "" {
		dest = filepath.Base(path.Base(pkg.Request.URL.Path)) // never leaves the current directory
		if dest == "." || dest == "/" || dest == string(filepath.Separator) {
			dest = strings.Join(in.PathArgs, "-") + ".tgz"
		}
	}
	file, err := os.Create(dest)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(file, pkg.Body); err != nil {
		file.Close()
		return "", fmt.Errorf("writing %s: %w", dest, err)
	}
	return dest, file.Close()
}

// url builds the request URL: path parameters are escaped into the path and
// list values of the query are comma separated, as the API documents.
func (c *Client) url(ep Endpoint, in Request) (string, error) {
	params := ep.PathParams()
	if len(in.PathArgs) != len(params) {
		return "", fmt.Errorf("%s %s needs %d path argument(s) %v, got %d",
			ep.Method, ep.Path, len(params), params, len(in.PathArgs))
	}
	p := ep.Path
	for i, name := range params {
		if in.PathArgs[i] == "" {
			return "", fmt.Errorf("path argument %s is empty", name)
		}
		p = strings.Replace(p, "{"+name+"}", url.PathEscape(in.PathArgs[i]), 1)
	}

	query := url.Values{}
	for name, value := range in.Query {
		query.Set(name, queryValue(value))
	}
	target := c.baseURL + apiPrefix + p
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	return target, nil
}

func queryValue(v any) string {
	switch v := v.(type) {
	case []string:
		return strings.Join(v, ",")
	case []int:
		parts := make([]string, len(v))
		for i, n := range v {
			parts[i] = fmt.Sprint(n)
		}
		return strings.Join(parts, ",")
	default:
		return fmt.Sprint(v)
	}
}

// send runs a request with the session attached and reads the whole reply.
func (c *Client) send(req *http.Request) (*Response, error) {
	req.Header.Set("User-Agent", userAgent)
	if c.token != "" {
		req.Header.Set("X-Auth-Token", c.token)
	}
	if c.cookie != "" {
		req.Header.Set("Cookie", c.cookie)
	}
	// Session authentication rejects state-changing requests that do not
	// echo the CSRF cookie and name the site as their origin.
	if csrf := c.csrfToken(); csrf != "" && req.Method != http.MethodGet && req.Method != http.MethodHead {
		req.Header.Set("X-CSRFToken", csrf)
		req.Header.Set("Referer", c.baseURL+"/")
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	return &Response{StatusCode: resp.StatusCode, Header: resp.Header, Body: body}, nil
}

// cookies returns the session cookies held for the API host.
func (c *Client) cookies() []*http.Cookie {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return nil
	}
	return c.http.Jar.Cookies(u)
}

// csrfCookies are the names the CSRF cookie goes by: the one Splunkbase sets,
// then the default of the framework it is built on.
var csrfCookies = []string{"csrf_splunkbase_token", "csrftoken"}

func (c *Client) csrfToken() string {
	for _, ck := range c.cookies() {
		if slices.Contains(csrfCookies, ck.Name) {
			return ck.Value
		}
	}
	for part := range strings.SplitSeq(c.cookie, ";") {
		if name, value, ok := strings.Cut(strings.TrimSpace(part), "="); ok && slices.Contains(csrfCookies, name) {
			return value
		}
	}
	return ""
}

// APIError is an error status returned by the API.
type APIError struct {
	StatusCode int
	Message    string // the API's explanation, or the raw body when it gave none
}

func (e *APIError) Error() string {
	return fmt.Sprintf("splunkbase: %d %s: %s", e.StatusCode, http.StatusText(e.StatusCode), e.Message)
}

// Unauthenticated reports whether the API refused the call for lack of a
// valid session, as opposed to lack of permission.
func (e *APIError) Unauthenticated() bool {
	return e.StatusCode == http.StatusUnauthorized ||
		(e.StatusCode == http.StatusForbidden && strings.Contains(e.Message, "credentials were not provided"))
}

func newAPIError(resp *Response) *APIError {
	var body struct {
		Detail  string `json:"detail"`
		Message string `json:"message"`
		Error   string `json:"error"`
		Errors  any    `json:"errors"` // a sentence, or an object of field errors
	}
	_ = json.Unmarshal(resp.Body, &body) // validation errors and HTML pages fall back to the raw body
	errs, _ := body.Errors.(string)

	raw := strings.TrimSpace(string(bytes.ToValidUTF8(resp.Body, nil)))
	if len(raw) > 500 {
		raw = raw[:500] + "…"
	}
	return &APIError{
		StatusCode: resp.StatusCode,
		Message:    cmp.Or(body.Detail, body.Message, body.Error, errs, raw, "no details"),
	}
}
