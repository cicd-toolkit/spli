package splunkbase

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// loginAPI answers a login as the live API does: two cookies, the session one
// lasting twelve hours, and the token in an Atom feed.
func loginAPI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == loginPath {
		http.SetCookie(w, &http.Cookie{Name: "csrf_splunkbase_token", Value: "csrf", Path: "/", MaxAge: 31449600})
		http.SetCookie(w, &http.Cookie{Name: "sessionid", Value: "sess", Path: "/", MaxAge: 43200, HttpOnly: true})
		fmt.Fprint(w, `<feed xmlns="http://www.w3.org/2005/Atom"><title>Authentication Token</title><id>tok-123</id></feed>`)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func TestSession_IsWhatLoginOpened(t *testing.T) {
	client, _ := fakeAPI(t, loginAPI)
	require.NoError(t, client.Login(t.Context(), "user", "pass"))

	session := client.Session()
	assert.Equal(t, "tok-123", session.Token)
	assert.Equal(t, map[string]string{"sessionid": "sess", "csrf_splunkbase_token": "csrf"}, session.Cookies)
	assert.WithinDuration(t, time.Now().Add(12*time.Hour), session.Expires, time.Minute,
		"the session ends when its shortest-lived cookie does")
	assert.True(t, session.Valid(time.Now()))
}

func TestSession_RestoredInAnotherClient(t *testing.T) {
	opened, _ := fakeAPI(t, loginAPI)
	require.NoError(t, opened.Login(t.Context(), "user", "pass"))

	client, seen := fakeAPI(t, nil)
	client.Restore(opened.Session())
	_, err := client.Call(t.Context(), endpoint(t, "", "whoami"), Request{})
	require.NoError(t, err)
	_, err = client.Call(t.Context(), endpoint(t, "app", "submit"), Request{PathArgs: []string{"my_app"}})
	require.NoError(t, err)

	require.Len(t, *seen, 2, "a restored session needs no login")
	for _, call := range *seen {
		assert.Equal(t, "tok-123", call.header.Get("X-Auth-Token"))
		assert.Contains(t, call.header.Get("Cookie"), "sessionid=sess")
	}
	assert.Equal(t, "csrf", (*seen)[1].header.Get("X-CSRFToken"), "writes need the CSRF token of the session")
	assert.Equal(t, opened.Session().Expires, client.Session().Expires)
}

func TestSession_Valid(t *testing.T) {
	now := time.Now()
	open := Session{Token: "tok", Expires: now.Add(time.Hour)}

	assert.True(t, open.Valid(now))
	assert.False(t, open.Valid(now.Add(56*time.Minute)), "the last minutes are not trusted: a command may outlast them")
	assert.False(t, open.Valid(now.Add(2*time.Hour)))
	assert.False(t, Session{Expires: now.Add(time.Hour)}.Valid(now), "nothing to send")
	assert.False(t, Session{}.Valid(now))
	assert.True(t, Session{Cookies: map[string]string{"sessionid": "s"}, Expires: now.Add(time.Hour)}.Valid(now))
}

func TestSessionExpiry(t *testing.T) {
	now := time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)
	header := func(cookies ...string) http.Header { return http.Header{"Set-Cookie": cookies} }

	assert.Equal(t, now.Add(12*time.Hour), sessionExpiry(header(), now), "a reply that does not say: the usual lifetime")
	assert.Equal(t, now.Add(time.Hour), sessionExpiry(header("sessionid=s; Max-Age=3600", "csrf=c; Max-Age=31449600"), now))
	assert.Equal(t, now.Add(2*time.Hour),
		sessionExpiry(header("sessionid=s; Expires=Sat, 12 Dec 2026 12:00:00 GMT"), now))
	assert.Equal(t, now.Add(12*time.Hour), sessionExpiry(header("sessionid=s; Max-Age=999999"), now),
		"never longer than Splunkbase keeps a session")
}
