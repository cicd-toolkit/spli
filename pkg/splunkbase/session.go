package splunkbase

import (
	"net/http"
	"net/url"
	"time"
)

// sessionLifetime is how long Splunkbase keeps a session open; it is used
// when the login reply does not say.
const sessionLifetime = 12 * time.Hour

// Session is an open Splunkbase session: what Login obtains, in a form that
// can be stored and handed to a later Client with Restore.
type Session struct {
	Token   string            `json:"token,omitempty"`
	Cookies map[string]string `json:"cookies,omitempty"`
	Expires time.Time         `json:"expires"`
}

// Valid reports whether the session can still be used at the given time. The
// last minutes of a session are not trusted: a command may outlast them.
func (s Session) Valid(now time.Time) bool {
	return (s.Token != "" || len(s.Cookies) > 0) && now.Add(5*time.Minute).Before(s.Expires)
}

// Session returns the session opened by Login, to store for a later Client.
func (c *Client) Session() Session {
	cookies := map[string]string{}
	for _, ck := range c.cookies() {
		cookies[ck.Name] = ck.Value
	}
	return Session{Token: c.token, Cookies: cookies, Expires: c.expires}
}

// Restore makes the client use a session opened earlier, instead of Login.
func (c *Client) Restore(s Session) {
	c.token, c.expires = s.Token, s.Expires
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return
	}
	var cookies []*http.Cookie
	for name, value := range s.Cookies {
		cookies = append(cookies, &http.Cookie{Name: name, Value: value, Path: "/"})
	}
	c.http.Jar.SetCookies(u, cookies)
}

// sessionExpiry returns when the session opened by a login reply ends: when
// its first cookie to expire does, or after the usual lifetime if none says.
func sessionExpiry(header http.Header, now time.Time) time.Time {
	expires := now.Add(sessionLifetime)
	for _, ck := range (&http.Response{Header: header}).Cookies() {
		switch {
		case ck.MaxAge > 0:
			expires = earliest(expires, now.Add(time.Duration(ck.MaxAge)*time.Second))
		case !ck.Expires.IsZero():
			expires = earliest(expires, ck.Expires)
		}
	}
	return expires
}

func earliest(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}
