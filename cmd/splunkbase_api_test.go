package cmd

import (
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cicd-toolkit/spli/pkg/splunkbase"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sbRequest is what the fake Splunkbase saw of one request.
type sbRequest struct {
	method, uri, body, token, contentType string
}

// multipartForm decodes the body of a multipart request into its text fields
// and its files, each file as "filename:content".
func (r sbRequest) multipartForm(t *testing.T) (fields map[string][]string, files map[string]string) {
	t.Helper()
	_, params, err := mime.ParseMediaType(r.contentType)
	require.NoError(t, err, "not a multipart request: %q", r.contentType)
	form, err := multipart.NewReader(strings.NewReader(r.body), params["boundary"]).ReadForm(1 << 20)
	require.NoError(t, err)

	files = map[string]string{}
	for field, headers := range form.File {
		file, err := headers[0].Open()
		require.NoError(t, err)
		content, _ := io.ReadAll(file)
		files[field] = headers[0].Filename + ":" + string(content)
	}
	return form.Value, files
}

// fakeSplunkbase starts a fake Splunkbase that answers with reply (200 {} when
// nil) and points an isolated environment at it. It returns the requests the
// fake has received so far.
func fakeSplunkbase(t *testing.T, reply http.HandlerFunc) *[]sbRequest {
	t.Helper()
	seen := &[]sbRequest{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*seen = append(*seen, sbRequest{r.Method, r.URL.RequestURI(), string(body), r.Header.Get("X-Auth-Token"), r.Header.Get("Content-Type")})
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
	t.Setenv("SPLUNKBASE_URL", srv.URL)
	return seen
}

// runSB runs `spli splunkbase <args>` against a fake Splunkbase, using an
// empty config plus the given SPLUNKBASE_* settings.
func runSB(t *testing.T, reply http.HandlerFunc, settings map[string]string, args ...string) (string, []sbRequest, error) {
	t.Helper()
	seen := fakeSplunkbase(t, reply)
	for key, value := range settings {
		t.Setenv("SPLUNKBASE_"+key, value)
	}
	out, err := run(t, "", append([]string{"splunkbase"}, args...)...)
	return out, *seen, err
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

func TestSplunkbase_EnvironmentAccountBeatsTheStoredOne(t *testing.T) {
	seen := fakeSplunkbase(t, nil)
	_, err := run(t, "", "splunkbase", "setup", "--username", "file-user", "--password", "file-pass")
	require.NoError(t, err)

	_, err = run(t, "", "splunkbase", "whoami")
	require.NoError(t, err)
	assert.Equal(t, "password=file-pass&username=file-user", (*seen)[0].body, "the stored account is used on its own")

	t.Setenv("SPLUNKBASE_USERNAME", "env-user")
	t.Setenv("SPLUNKBASE_PASSWORD", "env-pass")
	_, err = run(t, "", "splunkbase", "whoami")
	require.NoError(t, err)
	assert.Equal(t, "password=env-pass&username=env-user", (*seen)[2].body)
}

func TestSplunkbase_EnvironmentAccountNeedsNoConfigFile(t *testing.T) {
	seen := fakeSplunkbase(t, nil)
	t.Setenv("SPLUNKBASE_USERNAME", "env-user")
	t.Setenv("SPLUNKBASE_PASSWORD", "env-pass")

	_, err := run(t, "", "splunkbase", "whoami")
	require.NoError(t, err)

	assert.Equal(t, "password=env-pass&username=env-user", (*seen)[0].body)
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	assert.NoFileExists(t, filepath.Join(home, ".spli", "config"))
}

func TestSplunkbase_LegacyVariablesStillWork(t *testing.T) {
	seen := fakeSplunkbase(t, nil)
	t.Setenv("SPLUNK_SPLUNKBASE_USERNAME", "legacy-user")
	t.Setenv("SPLUNK_SPLUNKBASE_PASSWORD", "legacy-pass")

	_, err := run(t, "", "splunkbase", "whoami")
	require.NoError(t, err)
	assert.Equal(t, "password=legacy-pass&username=legacy-user", (*seen)[0].body)

	t.Setenv("SPLUNKBASE_USERNAME", "env-user")
	_, err = run(t, "", "splunkbase", "whoami")
	require.NoError(t, err)
	assert.Equal(t, "password=legacy-pass&username=env-user", (*seen)[2].body, "SPLUNKBASE_* wins over SPLUNK_SPLUNKBASE_*")
}

func TestInspectAccount_FlagsBeatEnvironmentBeatsConfigBeatsPrompt(t *testing.T) {
	isolate(t)
	account := func(stdin, flagUser, flagPass string) (string, string) {
		t.Helper()
		cmd := &cobra.Command{}
		cmd.SetIn(strings.NewReader(stdin))
		cmd.SetErr(io.Discard)
		username, password, err := splunkbaseCredentials(cmd, flagUser, flagPass)
		require.NoError(t, err)
		return username, password
	}

	username, password := account("typed-user\ntyped-pass\n", "", "")
	assert.Equal(t, []string{"typed-user", "typed-pass"}, []string{username, password}, "nothing configured: prompt")

	_, err := run(t, "", "splunkbase", "setup", "--username", "file-user", "--password", "file-pass")
	require.NoError(t, err)
	username, password = account("", "", "")
	assert.Equal(t, []string{"file-user", "file-pass"}, []string{username, password})

	t.Setenv("SPLUNKBASE_USERNAME", "env-user")
	t.Setenv("SPLUNKBASE_PASSWORD", "env-pass")
	username, password = account("", "", "")
	assert.Equal(t, []string{"env-user", "env-pass"}, []string{username, password})

	username, password = account("", "flag-user", "")
	assert.Equal(t, []string{"flag-user", "env-pass"}, []string{username, password})
}

func TestSplunkbase_PublicEndpointsSkipLogin(t *testing.T) {
	_, seen, err := runSB(t, nil, sbAccount, "agreement", "get")
	require.NoError(t, err)

	require.Len(t, seen, 1)
	assert.Equal(t, "/api/v2/agreement/", seen[0].uri)
}

// Endpoints documented as public still ask for a session when the app is not
// published: the live API answered a draft's "screenshot list" this way.
func TestSplunkbase_PublicEndpointLogsInWhenTheAPIAsksForASession(t *testing.T) {
	needsSession := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("X-Auth-Token") == "" {
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"detail":"Authentication credentials were not provided."}`)
			return
		}
		fmt.Fprint(w, `[{"id":19685}]`)
	}

	out, seen, err := runSB(t, needsSession, sbAccount, "screenshot", "list", "10886", "--jsonpath", "@this")
	require.NoError(t, err)
	assert.Equal(t, `[{"id":19685}]`, out)
	require.Len(t, seen, 3)
	assert.Empty(t, seen[0].token, "the first attempt is anonymous")
	assert.Equal(t, "/api/account:login/", seen[1].uri)
	assert.Equal(t, "/api/v2/apps/10886/screenshots/", seen[2].uri)
	assert.Equal(t, "tok-123", seen[2].token)

	_, seen, err = runSB(t, needsSession, nil, "screenshot", "list", "10886")
	assert.ErrorContains(t, err, "set SPLUNKBASE_USERNAME and SPLUNKBASE_PASSWORD")
	assert.Len(t, seen, 1, "without an account there is nothing to retry with")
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
	assert.ErrorContains(t, err, "SPLUNKBASE_COOKIE")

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

// These are replies the real API gave, with the command that got them.
func TestSplunkbase_ErrorsOfTheLiveAPI(t *testing.T) {
	tests := []struct {
		args    []string
		status  int
		reply   string
		wantErr string
	}{
		{[]string{"app", "get", "10886"}, 404, `{"detail":"No App matches the given query."}`,
			"splunkbase: 404 Not Found: No App matches the given query."},
		{[]string{"app", "namecheck", "--name", "Splunk Add-on for Microsoft Windows"}, 400, `{"name":["That app name is already taken"]}`,
			`splunkbase: 400 Bad Request: {"name":["That app name is already taken"]}`},
		{[]string{"app", "replace", "10886", "--name", "spli upload test"}, 400, `{"license_name":["License name is required."]}`,
			`splunkbase: 400 Bad Request: {"license_name":["License name is required."]}`},
		{[]string{"app", "update", "10889", "--data", "{}"}, 400, `{"non_field_errors":["At least one field is required"]}`,
			`splunkbase: 400 Bad Request: {"non_field_errors":["At least one field is required"]}`},
		{[]string{"app", "submit", "10891", "--accept-agreement=false"}, 400, `{"version_compatibility":{"non_field_errors":["This list may not be empty."]}}`,
			`splunkbase: 400 Bad Request: {"version_compatibility":{"non_field_errors":["This list may not be empty."]}}`},
		{[]string{"app", "reinstate", "10886"}, 400, `{"message":"Only manually archived apps can be reinstated"}`,
			"splunkbase: 400 Bad Request: Only manually archived apps can be reinstated"},
		{[]string{"app", "reinstate-update", "10891"}, 400, `{"message":"App does not meet reinstatement criteria"}`,
			"splunkbase: 400 Bad Request: App does not meet reinstatement criteria"},
		{[]string{"app", "reinstate", "1876"}, 403, `{"detail":"You do not have permission to perform this action."}`,
			"splunkbase: 403 Forbidden: You do not have permission to perform this action."},
		{[]string{"app", "owner", "set", "10891", "--created-by", "someone@example.com"}, 400, `{"created_by":["There exists another pending owner transfer"]}`,
			`splunkbase: 400 Bad Request: {"created_by":["There exists another pending owner transfer"]}`},
		{[]string{"app", "upload", "10886", "--filename", "a.tgz", "--s3-key", "media/uploaded/a.tgz"}, 409, `{"errors":"Only one release is allowed for a draft app."}`,
			"splunkbase: 409 Conflict: Only one release is allowed for a draft app."},
		{[]string{"app", "stats", "10886", "--category", "downloads", "--chart-type", "line", "--start-date", "2026-12-01", "--end-date", "2026-12-12"}, 400,
			`{"chart_type":["\"line\" is not a valid choice."],"category":["\"downloads\" is not a valid choice."]}`,
			`splunkbase: 400 Bad Request: {"chart_type":["\"line\" is not a valid choice."],"category":["\"downloads\" is not a valid choice."]}`},
		{[]string{"release", "report-analysis", "10891", "126418"}, 404, `{"message":"Request has no report analysis attached to it."}`,
			"splunkbase: 404 Not Found: Request has no report analysis attached to it."},
	}
	for _, tt := range tests {
		t.Run(strings.Join(tt.args[:2], " ")+" "+fmt.Sprint(tt.status), func(t *testing.T) {
			_, _, err := runSB(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.status)
				fmt.Fprint(w, tt.reply)
			}, sbAccount, tt.args...)
			assert.EqualError(t, err, tt.wantErr)
		})
	}
}
