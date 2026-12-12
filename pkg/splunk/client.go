// Package splunk is a client for a Splunk Enterprise instance.
//
// It talks to the management REST API (rest.go) with basic authentication,
// and to Splunk Web (web.go) with a logged-in browser-like session, for the
// operations that only the web interface offers.
package splunk

import (
	"cmp"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"time"

	"github.com/tidwall/gjson"
)

// Options locate a Splunk instance and the account to use.
type Options struct {
	Host        string // default "localhost"
	AdminPort   string // management port, default "8089"
	WebPort     string // Splunk Web port, default "8000"
	WebProtocol string // "http" or "https", default "http"
	Username    string
	Password    string
}

// Client is a session with one Splunk instance.
type Client struct {
	opts     Options
	http     *http.Client
	loggedIn bool // Splunk Web session is open
}

// New returns a client for the instance described by opts.
func New(opts Options) (*Client, error) {
	opts.Host = cmp.Or(opts.Host, "localhost")
	opts.AdminPort = cmp.Or(opts.AdminPort, "8089")
	opts.WebPort = cmp.Or(opts.WebPort, "8000")
	opts.WebProtocol = cmp.Or(opts.WebProtocol, "http")
	if opts.Username == "" || opts.Password == "" {
		return nil, errors.New("no Splunk username or password configured")
	}

	jar, _ := cookiejar.New(nil) // never fails with nil options
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// Splunk ships with a self-signed certificate, so its identity cannot be verified.
	transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec
	return &Client{
		opts: opts,
		http: &http.Client{Jar: jar, Transport: transport, Timeout: 2 * time.Minute},
	}, nil
}

// send runs a request and returns the body of a successful reply. An error
// status becomes an *Error carrying Splunk's own message.
func (c *Client) send(req *http.Request) ([]byte, error) {
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, &Error{StatusCode: resp.StatusCode, Message: errorMessage(body)}
	}
	return body, nil
}

// Error is an error status returned by Splunk.
type Error struct {
	StatusCode int
	Message    string
}

func (e *Error) Error() string {
	return fmt.Sprintf("splunk: %d %s: %s", e.StatusCode, http.StatusText(e.StatusCode), e.Message)
}

// errorMessage extracts the text of a REST error ({"messages":[{"text":...}]})
// or a Splunk Web one ({"message":...}), falling back to the start of the body.
func errorMessage(body []byte) string {
	for _, path := range []string{"messages.0.text", "message"} {
		if text := gjson.GetBytes(body, path).String(); text != "" {
			return text
		}
	}
	text := strings.TrimSpace(string(body))
	if len(text) > 300 {
		text = text[:300] + "…"
	}
	return cmp.Or(text, "no details")
}
