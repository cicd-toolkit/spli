package splunk

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// rest calls the management API and returns the JSON reply. The management
// port always speaks HTTPS.
func (c *Client) rest(ctx context.Context, method, path string, form url.Values) ([]byte, error) {
	separator := "?"
	if strings.Contains(path, "?") {
		separator = "&"
	}
	target := "https://" + c.opts.Host + ":" + c.opts.AdminPort + path + separator + "output_mode=json"
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return nil, err
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(c.opts.Username, c.opts.Password)
	return c.send(req)
}

// ServerInfo returns the instance's server/info entry.
func (c *Client) ServerInfo(ctx context.Context) ([]byte, error) {
	return c.rest(ctx, http.MethodGet, "/services/server/info", nil)
}

// Restart restarts splunkd.
func (c *Client) Restart(ctx context.Context) ([]byte, error) {
	return c.rest(ctx, http.MethodPost, "/services/server/control/restart", nil)
}

// RestartWebUI restarts Splunk Web only.
func (c *Client) RestartWebUI(ctx context.Context) ([]byte, error) {
	return c.rest(ctx, http.MethodPost, "/services/server/control/restart_webui", nil)
}

// Apps lists the installed apps: all of them, where Splunk would return the
// first 30 only.
func (c *Client) Apps(ctx context.Context) ([]byte, error) {
	return c.rest(ctx, http.MethodGet, "/services/apps/local?count=0", nil)
}

// App returns one installed app.
func (c *Client) App(ctx context.Context, name string) ([]byte, error) {
	return c.rest(ctx, http.MethodGet, "/services/apps/local/"+url.PathEscape(name), nil)
}

// CreateApp creates an empty app.
func (c *Client) CreateApp(ctx context.Context, name string) ([]byte, error) {
	return c.rest(ctx, http.MethodPost, "/services/apps/local", url.Values{"name": {name}})
}

// DeleteApp removes an installed app.
func (c *Client) DeleteApp(ctx context.Context, name string) ([]byte, error) {
	return c.rest(ctx, http.MethodDelete, "/services/apps/local/"+url.PathEscape(name), nil)
}
