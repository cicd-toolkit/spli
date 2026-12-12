package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sbSessions runs `spli splunkbase <args>` several times in one home
// directory against a fake Splunkbase that accepts the session token tok-123
// and no other, as long as rejectTokens is false.
type sbSessions struct {
	seen         *[]sbRequest
	rejectTokens bool
	home         string
}

func newSBSessions(t *testing.T) *sbSessions {
	t.Helper()
	s := &sbSessions{}
	s.seen = fakeSplunkbase(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if token := r.Header.Get("X-Auth-Token"); token != "tok-123" || s.rejectTokens {
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"detail":"Authentication credentials were not provided."}`)
			return
		}
		fmt.Fprint(w, `{"id":1,"username":"someone"}`)
	})
	for key, value := range sbAccount {
		t.Setenv("SPLUNKBASE_"+key, value)
	}
	var err error
	s.home, err = os.UserHomeDir()
	require.NoError(t, err)
	return s
}

func (s *sbSessions) file() string { return filepath.Join(s.home, ".spli", "splunkbase-session.json") }

// calls returns the requests made since the last time it was asked.
func (s *sbSessions) calls() []string {
	calls := sbURIs(*s.seen)
	*s.seen = nil
	return calls
}

func sbURIs(seen []sbRequest) []string {
	uris := make([]string, len(seen))
	for i, req := range seen {
		uris[i] = req.method + " " + req.uri
	}
	return uris
}

const (
	sbLoginRequest  = "POST /api/account:login/"
	sbWhoamiRequest = "GET /api/v2/whoami/"
)

func TestSplunkbaseSession_IsKeptBetweenCommands(t *testing.T) {
	s := newSBSessions(t)

	_, err := run(t, "", "splunkbase", "whoami")
	require.NoError(t, err)
	assert.Equal(t, []string{sbLoginRequest, sbWhoamiRequest}, s.calls())

	out, err := run(t, "", "splunkbase", "whoami", "--jsonpath", "username")
	require.NoError(t, err)
	assert.Equal(t, "someone", out)
	assert.Equal(t, []string{sbWhoamiRequest}, s.calls(), "the second command reuses the session of the first")

	// The session is as private as the config file, and says whose it is.
	info, err := os.Stat(s.file())
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	data, err := os.ReadFile(s.file())
	require.NoError(t, err)
	var stored map[string]any
	require.NoError(t, json.Unmarshal(data, &stored))
	assert.Equal(t, "user", stored["username"])
	assert.Equal(t, "tok-123", stored["token"])
	assert.NotContains(t, string(data), "pass", "the password is never written next to the session")
}

func TestSplunkbaseSession_ThatEndedIsReplaced(t *testing.T) {
	s := newSBSessions(t)
	_, err := run(t, "", "splunkbase", "whoami")
	require.NoError(t, err)
	s.calls()

	// Splunkbase forgot the session: the stored one is refused once.
	data, err := os.ReadFile(s.file())
	require.NoError(t, err)
	var stored map[string]any
	require.NoError(t, json.Unmarshal(data, &stored))
	stored["token"] = "gone"
	data, err = json.Marshal(stored)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(s.file(), data, 0o600))

	out, err := run(t, "", "splunkbase", "whoami", "--jsonpath", "username")
	require.NoError(t, err)
	assert.Equal(t, "someone", out)
	assert.Equal(t, []string{sbWhoamiRequest, sbLoginRequest, sbWhoamiRequest}, s.calls())

	_, err = run(t, "", "splunkbase", "whoami")
	require.NoError(t, err)
	assert.Equal(t, []string{sbWhoamiRequest}, s.calls(), "the new session took the place of the old one")
}

func TestSplunkbaseSession_ThatIsRefusedEvenWhenNew(t *testing.T) {
	s := newSBSessions(t)
	_, err := run(t, "", "splunkbase", "whoami")
	require.NoError(t, err)
	s.calls()
	s.rejectTokens = true

	_, err = run(t, "", "splunkbase", "whoami")
	assert.ErrorContains(t, err, "the session was not accepted")
	assert.Equal(t, []string{sbWhoamiRequest, sbLoginRequest, sbWhoamiRequest}, s.calls(), "one new login, then it gives up")
}

func TestSplunkbaseSession_IsNotUsedWhen(t *testing.T) {
	expire := func(t *testing.T, s *sbSessions, expires time.Time) {
		t.Helper()
		data, err := os.ReadFile(s.file())
		require.NoError(t, err)
		var stored map[string]any
		require.NoError(t, json.Unmarshal(data, &stored))
		stored["expires"] = expires
		data, err = json.Marshal(stored)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(s.file(), data, 0o600))
	}
	loggedIn := func(t *testing.T) *sbSessions {
		t.Helper()
		s := newSBSessions(t)
		_, err := run(t, "", "splunkbase", "whoami")
		require.NoError(t, err)
		s.calls()
		return s
	}
	again := []string{sbLoginRequest, sbWhoamiRequest}

	t.Run("it has expired", func(t *testing.T) {
		s := loggedIn(t)
		expire(t, s, time.Now().Add(-time.Minute))
		_, err := run(t, "", "splunkbase", "whoami")
		require.NoError(t, err)
		assert.Equal(t, again, s.calls())
	})

	t.Run("it is about to expire", func(t *testing.T) {
		s := loggedIn(t)
		expire(t, s, time.Now().Add(2*time.Minute))
		_, err := run(t, "", "splunkbase", "whoami")
		require.NoError(t, err)
		assert.Equal(t, again, s.calls())
	})

	t.Run("it belongs to another account", func(t *testing.T) {
		s := loggedIn(t)
		t.Setenv("SPLUNKBASE_USERNAME", "someone-else")
		_, err := run(t, "", "splunkbase", "whoami")
		require.NoError(t, err)
		assert.Equal(t, again, s.calls())
	})

	t.Run("the file is damaged", func(t *testing.T) {
		s := loggedIn(t)
		require.NoError(t, os.WriteFile(s.file(), []byte("{not json"), 0o600))
		_, err := run(t, "", "splunkbase", "whoami")
		require.NoError(t, err)
		assert.Equal(t, again, s.calls())
	})

	t.Run("a cookie is configured", func(t *testing.T) {
		s := loggedIn(t)
		t.Setenv("SPLUNKBASE_COOKIE", "sessionid=browser")
		_, err := run(t, "", "splunkbase", "whoami")
		assert.Error(t, err, "the fake accepts the token only: the cookie was sent in its place")
		assert.Equal(t, []string{sbWhoamiRequest}, s.calls())
	})

	t.Run("the call is anonymous", func(t *testing.T) {
		s := loggedIn(t)
		_, _ = run(t, "", "splunkbase", "agreement", "get")
		calls := *s.seen
		require.NotEmpty(t, calls)
		assert.Empty(t, calls[0].token, "a public endpoint is first asked without the session")
	})
}

func TestSplunkbaseSession_IsForgotten(t *testing.T) {
	t.Run("by logout", func(t *testing.T) {
		s := newSBSessions(t)
		_, err := run(t, "", "splunkbase", "whoami")
		require.NoError(t, err)
		s.calls()

		out, err := run(t, "", "splunkbase", "logout")
		require.NoError(t, err)
		assert.Equal(t, "Forgot the stored Splunkbase session", out)
		assert.NoFileExists(t, s.file())
		assert.Empty(t, s.calls(), "logout only removes the file")

		out, err = run(t, "", "splunkbase", "logout")
		require.NoError(t, err)
		assert.Equal(t, "There was no stored Splunkbase session", out)

		_, err = run(t, "", "splunkbase", "whoami")
		require.NoError(t, err)
		assert.Equal(t, []string{sbLoginRequest, sbWhoamiRequest}, s.calls())
	})

	t.Run("when another account is stored", func(t *testing.T) {
		s := newSBSessions(t)
		_, err := run(t, "", "splunkbase", "whoami")
		require.NoError(t, err)
		require.FileExists(t, s.file())

		_, err = run(t, "", "splunkbase", "setup", "--username", "user", "--password", "changed")
		require.NoError(t, err)
		assert.NoFileExists(t, s.file())
	})
}

// A session that cannot be stored costs a login per command, no more. A
// directory stands where the file should be: that stops even root, which the
// tests run as when the Docker image is built.
func TestSplunkbaseSession_ThatCannotBeStored(t *testing.T) {
	s := newSBSessions(t)
	require.NoError(t, os.MkdirAll(filepath.Join(s.file(), "in the way"), 0o700))

	for range 2 {
		_, err := run(t, "", "splunkbase", "whoami")
		require.NoError(t, err)
		assert.Equal(t, []string{sbLoginRequest, sbWhoamiRequest}, s.calls())
	}
	leftovers, err := filepath.Glob(filepath.Join(s.home, ".spli", ".splunkbase-session-*"))
	require.NoError(t, err)
	assert.Empty(t, leftovers, "the file written aside is removed when it cannot be moved into place")
}
