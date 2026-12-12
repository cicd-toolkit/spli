package cmd

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cicd-toolkit/spli/pkg/splunkbase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sbRequest is what the fake Splunkbase saw of one request.
type sbRequest struct {
	method, uri, body, token string
}

// runSB runs `spli splunkbase <args>` against a fake Splunkbase that answers
// with reply (200 {} when nil), using an empty config plus the given
// SPLUNK_SPLUNKBASE_* settings.
func runSB(t *testing.T, reply http.HandlerFunc, settings map[string]string, args ...string) (string, []sbRequest, error) {
	t.Helper()
	var seen []sbRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		seen = append(seen, sbRequest{r.Method, r.URL.RequestURI(), string(body), r.Header.Get("X-Auth-Token")})
		if r.URL.Path == "/api/account:login/" {
			fmt.Fprint(w, `<feed><id>tok-123</id></feed>`)
			return
		}
		if reply != nil {
			reply(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{}`)
	}))
	t.Cleanup(srv.Close)

	isolate(t)
	for key, value := range settings {
		t.Setenv("SPLUNK_SPLUNKBASE_"+key, value)
	}
	t.Setenv("SPLUNK_SPLUNKBASE_URL", srv.URL)

	out, err := run(t, "", append([]string{"splunkbase"}, args...)...)
	return out, seen, err
}

var sbAccount = map[string]string{"USERNAME": "user", "PASSWORD": "pass"}

func TestSplunkbase_EveryEndpointHasACommand(t *testing.T) {
	sb := newSplunkbaseCmd()

	for _, ep := range splunkbase.Endpoints() {
		path := append(strings.Fields(ep.Group), ep.Name)
		cmd, rest, err := sb.Find(path)
		require.NoError(t, err, path)
		assert.Empty(t, rest, "no command for %v", path)
		assert.Equal(t, ep.Name, cmd.Name())
		assert.Equal(t, ep.Summary, cmd.Short)
	}
}

func TestSplunkbase_QueryFlags(t *testing.T) {
	reply := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"total":2,"results":[{"app_id":"a"},{"app_id":"b"}]}`)
	}
	out, seen, err := runSB(t, reply, nil,
		"app", "list", "--query", "aws", "--ids", "742,833", "--cloud-compatible", "true", "--limit", "2",
		"--jsonpath", "results.#.app_id")
	require.NoError(t, err)

	require.Len(t, seen, 1, "an anonymous call must not log in")
	assert.Equal(t, "GET", seen[0].method)
	assert.Equal(t, "/api/v2/apps/?cloud_compatible=true&ids=742%2C833&limit=2&query=aws", seen[0].uri)
	assert.Equal(t, `["a","b"]`, out)
}

func TestSplunkbase_JSONBodyFromFlagsAndData(t *testing.T) {
	_, seen, err := runSB(t, nil, nil,
		"release", "update", "my_app", "1.0.0",
		"--data", `{"schedule_release":null,"release_notes":"from data"}`,
		"--release-notes", "from flag", "--public=false", "--cim-versions", "4.x,5.x")
	require.NoError(t, err)

	require.Len(t, seen, 1)
	assert.Equal(t, "PATCH", seen[0].method)
	assert.Equal(t, "/api/v2/apps/my_app/releases/1.0.0/", seen[0].uri)
	assert.JSONEq(t, `{"schedule_release":null,"release_notes":"from flag","public":false,"CIM_versions":["4.x","5.x"]}`, seen[0].body)
}

func TestSplunkbase_DataFromFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "body.json")
	require.NoError(t, os.WriteFile(file, []byte(`{"app":42,"role":"EDITOR","target":"alice"}`), 0o644))

	_, seen, err := runSB(t, nil, nil, "invitation", "create", "--data", "@"+file)
	require.NoError(t, err)
	assert.JSONEq(t, `{"app":42,"role":"EDITOR","target":"alice"}`, seen[0].body)
}

func TestSplunkbase_UploadsFiles(t *testing.T) {
	icon := filepath.Join(t.TempDir(), "icon.png")
	require.NoError(t, os.WriteFile(icon, []byte("png-bytes"), 0o644))

	_, seen, err := runSB(t, nil, nil, "icon", "upload", "my_app", "--file", icon)
	require.NoError(t, err)

	assert.Equal(t, "/api/v2/apps/my_app/icon/", seen[0].uri)
	assert.Contains(t, seen[0].body, `filename="icon.png"`)
	assert.Contains(t, seen[0].body, "png-bytes")
}

func TestSplunkbase_LogsInWhenAnAccountIsConfigured(t *testing.T) {
	_, seen, err := runSB(t, nil, sbAccount, "whoami")
	require.NoError(t, err)

	require.Len(t, seen, 2)
	assert.Equal(t, "/api/account:login/", seen[0].uri)
	assert.Equal(t, "password=pass&username=user", seen[0].body)
	assert.Equal(t, "/api/v2/whoami/", seen[1].uri)
	assert.Equal(t, "tok-123", seen[1].token)
}

func TestSplunkbase_PublicEndpointsSkipLogin(t *testing.T) {
	_, seen, err := runSB(t, nil, sbAccount, "agreement", "get")
	require.NoError(t, err)

	require.Len(t, seen, 1)
	assert.Equal(t, "/api/v2/agreement/", seen[0].uri)
}

func TestSplunkbase_ConfiguredCookieReplacesLogin(t *testing.T) {
	settings := map[string]string{"USERNAME": "user", "PASSWORD": "pass", "COOKIE": "sessionid=browser"}
	_, seen, err := runSB(t, nil, settings, "whoami")
	require.NoError(t, err)

	require.Len(t, seen, 1)
	assert.Equal(t, "/api/v2/whoami/", seen[0].uri)
}

func TestSplunkbase_ErrorsSayWhatToDo(t *testing.T) {
	unauthenticated := func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"detail":"Authentication credentials were not provided."}`)
	}

	_, _, err := runSB(t, unauthenticated, nil, "whoami")
	assert.ErrorContains(t, err, "Authentication credentials were not provided.")
	assert.ErrorContains(t, err, "spli splunkbase setup")

	_, _, err = runSB(t, unauthenticated, sbAccount, "whoami")
	assert.ErrorContains(t, err, "splunkbase_cookie")

	_, _, err = runSB(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"detail":"Not found."}`)
	}, nil, "info", "missing_app")
	assert.EqualError(t, err, "splunkbase: 404 Not Found: Not found.")
}

func TestSplunkbase_ArgumentValidation(t *testing.T) {
	_, seen, err := runSB(t, nil, nil, "app", "rating", "set", "my_app")
	assert.ErrorContains(t, err, `required flag(s) "user-rating" not set`)
	assert.Empty(t, seen)

	_, seen, err = runSB(t, nil, nil, "release", "delete", "my_app")
	assert.ErrorContains(t, err, "accepts 2 arg(s), received 1")
	assert.Empty(t, seen)

	_, seen, err = runSB(t, nil, nil, "app", "update", "my_app", "--encrypted-code-questionnaire", "{not json")
	assert.ErrorContains(t, err, "--encrypted-code-questionnaire is not valid JSON")
	assert.Empty(t, seen)
}

func TestSplunkbase_PrintsNonJSONResponsesAsTheyAre(t *testing.T) {
	out, _, err := runSB(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/csv")
		fmt.Fprint(w, "version,user_name\n1.0.0,alice\n")
	}, nil, "app", "leads", "my_app", "--format", "csv")
	require.NoError(t, err)
	assert.Equal(t, "version,user_name\n1.0.0,alice", out)
}

func TestSplunkbase_DownloadSavesThePackage(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "pkg.tgz")
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "package-bytes")
	}))
	t.Cleanup(cdn.Close)

	out, seen, err := runSB(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, cdn.URL+"/my_app_100.tgz", http.StatusFound)
	}, nil, "release", "download", "my_app", "1.0.0", "--lead", "true", "-o", dest)
	require.NoError(t, err)

	assert.Equal(t, "/api/v2/apps/my_app/releases/1.0.0/download/?lead=true", seen[0].uri)
	assert.Equal(t, dest, out)
	content, err := os.ReadFile(dest)
	require.NoError(t, err)
	assert.Equal(t, "package-bytes", string(content))
}
