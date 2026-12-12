package cmd

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/cicd-toolkit/spli/pkg/splunkbase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sbPublishFake answers the calls of `splunkbase publish` for an account
// without apps, with replies shaped like the live API's. The app it creates is
// 10895, the package 70552 and the release 126421.
type sbPublishFake struct {
	missing string // JSON list of the fields the draft still needs, none when empty
	seen    *[]sbRequest
}

func (f *sbPublishFake) start(t *testing.T) {
	t.Helper()
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(storage.Close)

	mux := http.NewServeMux()
	reply := func(pattern, format string, args ...any) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, format, args...)
		})
	}
	reply("GET /api/v2/whoami/", `{"id":1,"username":"someone","apps":[],"apps_drafts":[]}`)
	reply("POST /api/v2/apps/", `{"id":10895,"name":"My App"}`)
	reply("GET /api/v2/apps/{app}/", `{"id":10891,"app_id":"my_app"}`)
	reply("GET /api/v2/agreement/", `{"agreement":{"id":35,"version_string":"1.2","content":"..."}}`)
	reply("GET /api/v2/apps/{app}/agreements/", `[]`)
	reply("POST /api/v2/apps/{app}/agreements/35/owner_accept/", ``)
	reply("GET /api/v2/apps/{app}/releases/", `{"total":0,"results":[]}`)
	reply("POST /api/v2/presigned_url/", `{"url":%q,"fields":{"key":"media/uploaded/abc.tgz"}}`, storage.URL)
	reply("POST /api/v2/apps/{app}/upload/", `{"id":70552}`)
	reply("GET /api/v2/apps/validation/70552/", `{"result":"Pass","details":{}}`)
	reply("GET /api/v2/apps/{app}/packages/70552/", `{"status":"pass","release_id":126421,"errors":[]}`)
	reply("PATCH /api/v2/apps/{app}/", `{"id":10895}`)
	reply("PATCH /api/v2/apps/{app}/releases/126421/", `{"id":126421}`)
	reply("GET /api/v2/apps/{app}/required_fields/", `{"required_fields":["name"],"missing_fields":%s}`, cmpOrJSON(f.missing))
	reply("POST /api/v2/apps/{app}/submit/", `{}`)

	f.seen = fakeSplunkbase(t, mux.ServeHTTP)
	for key, value := range sbAccount {
		t.Setenv("SPLUNKBASE_"+key, value)
	}
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile("my_app-1.0.0.tgz", []byte("package-bytes"), 0o644))
}

func cmpOrJSON(list string) string {
	if list == "" {
		return "[]"
	}
	return list
}

// body returns the body of the one request made with this method and path.
func (f *sbPublishFake) body(t *testing.T, call string) string {
	t.Helper()
	for _, req := range *f.seen {
		if req.method+" "+req.uri == call {
			return req.body
		}
	}
	require.Failf(t, "no such request", "%s was not called; the calls were %v", call, sbURIs(*f.seen))
	return ""
}

const sbPublishYAML = `# what "spli splunkbase publish" should make of the app
name: My App
app_type: addon
categories: [9]
license_name: Apache License Version 2.0
display_editors: false
release:
  release_notes: First release.
  product_versions: ["10.4"]
`

func TestSplunkbasePublish(t *testing.T) {
	fake := &sbPublishFake{}
	fake.start(t)
	require.NoError(t, os.WriteFile("splunkbase.yaml", []byte(sbPublishYAML), 0o644))

	stdout, stderr, err := runAll(t, "", "splunkbase", "publish", "my_app-1.0.0.tgz")
	require.NoError(t, err)

	assert.JSONEq(t, `{"app":"10895","created":true,"package":"70552","release":"126421","validation":"Pass","draft":false,"submitted":true}`, stdout)
	assert.Equal(t, []string{
		"POST /api/account:login/",
		"GET /api/v2/whoami/",
		"POST /api/v2/apps/",
		"GET /api/v2/agreement/",
		"GET /api/v2/apps/10895/agreements/",
		"POST /api/v2/apps/10895/agreements/35/owner_accept/",
		"GET /api/v2/apps/10895/releases/",
		"POST /api/v2/presigned_url/",
		"POST /api/v2/apps/10895/upload/",
		"GET /api/v2/apps/validation/70552/",
		"GET /api/v2/apps/10895/packages/70552/",
		"PATCH /api/v2/apps/10895/",
		"PATCH /api/v2/apps/10895/releases/126421/",
		"GET /api/v2/apps/10895/required_fields/",
		"POST /api/v2/apps/10895/submit/",
	}, sbURIs(*fake.seen))

	assert.JSONEq(t, `{"app_type":"addon","categories":[9],"license_name":"Apache License Version 2.0","display_editors":false}`,
		fake.body(t, "PATCH /api/v2/apps/10895/"))
	assert.JSONEq(t, `{"release_notes":"First release.","product_versions":["10.4"]}`,
		fake.body(t, "PATCH /api/v2/apps/10895/releases/126421/"))
	created, _ := (*fake.seen)[2].multipartForm(t)
	assert.Equal(t, map[string][]string{"draft": {"true"}, "name": {"My App"}}, created)

	assert.Contains(t, stderr, `Created the draft app 10895, "My App"`)
	assert.Contains(t, stderr, "Accepted the Splunk Developer Agreement 1.2 for app 10895")
	assert.Contains(t, stderr, "Submitted app 10895 for publication")
}

func TestSplunkbasePublish_StoppingBeforeTheSubmission(t *testing.T) {
	fake := &sbPublishFake{missing: `["license_url","description"]`}
	fake.start(t)
	require.NoError(t, os.WriteFile("listing.yaml", []byte("name: My App\n"), 0o644))

	stdout, err := run(t, "", "splunkbase", "publish", "my_app-1.0.0.tgz",
		"--file", "listing.yaml", "--submit=false", "--accept-agreement=false", "--jsonpath", "missing_fields")
	require.NoError(t, err)

	assert.Equal(t, `["license_url","description"]`, stdout)
	calls := sbURIs(*fake.seen)
	assert.NotContains(t, calls, "POST /api/v2/apps/10895/submit/")
	assert.NotContains(t, calls, "GET /api/v2/agreement/")
	assert.NotContains(t, calls, "PATCH /api/v2/apps/10895/", "a file with a name only sets nothing")
}

func TestSplunkbasePublish_DraftThatIsNotComplete(t *testing.T) {
	fake := &sbPublishFake{missing: `["license_url"]`}
	fake.start(t)
	require.NoError(t, os.WriteFile("splunkbase.yaml", []byte("name: My App\n"), 0o644))

	stdout, err := run(t, "", "splunkbase", "publish", "my_app-1.0.0.tgz", "--jsonpath", "{draft,submitted,release}")

	assert.EqualError(t, err, "the draft cannot be submitted yet, it still needs: license_url")
	assert.JSONEq(t, `{"draft":true,"submitted":false,"release":"126421"}`, stdout, "what was done is printed all the same")
	assert.NotContains(t, sbURIs(*fake.seen), "POST /api/v2/apps/10895/submit/")
}

func TestSplunkbasePublish_AppNamedByID(t *testing.T) {
	fake := &sbPublishFake{}
	fake.start(t)
	require.NoError(t, os.WriteFile("splunkbase.yaml", []byte("app: 10891\nrelease:\n  public: false\n"), 0o644))

	stdout, err := run(t, "", "splunkbase", "publish", "my_app-1.0.0.tgz", "--jsonpath", "{app,created,submitted}")
	require.NoError(t, err)

	assert.JSONEq(t, `{"app":"10891","created":false,"submitted":false}`, stdout)
	calls := sbURIs(*fake.seen)
	assert.Contains(t, calls, "GET /api/v2/apps/10891/")
	assert.NotContains(t, calls, "POST /api/v2/apps/")
	assert.NotContains(t, calls, "POST /api/v2/apps/10891/submit/", "an app that is not a draft is not submitted")
	assert.JSONEq(t, `{"public":false}`, fake.body(t, "PATCH /api/v2/apps/10891/releases/126421/"))
}

func TestSplunkbasePublish_Mistakes(t *testing.T) {
	tests := []struct {
		name    string
		file    string // content of splunkbase.yaml; empty: no file
		args    []string
		wantErr string
	}{
		{"no file", "", nil, "the file describes the app to publish; name another with --file"},
		{"not YAML", "name: [unclosed\n", nil, "parsing splunkbase.yaml"},
		{"release that is not a mapping", "name: My App\nrelease: 1.0.0\n", nil, "release must be a mapping of release fields"},
		{"misspelt field", "name: My App\ndescripton: typo\n", nil, `unknown field "descripton"`},
		{"misspelt release field", "name: My App\nrelease:\n  notes: x\n", nil, `release: unknown field "notes"`},
		{"no app", "app_type: addon\n", nil, "no app to publish to"},
		{"no package", "name: My App\n", []string{"missing.tgz"}, "missing.tgz"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &sbPublishFake{}
			fake.start(t)
			if tt.file != "" {
				require.NoError(t, os.WriteFile("splunkbase.yaml", []byte(tt.file), 0o644))
			}
			args := tt.args
			if args == nil {
				args = []string{"my_app-1.0.0.tgz"}
			}

			stdout, err := run(t, "", append([]string{"splunkbase", "publish"}, args...)...)
			assert.ErrorContains(t, err, tt.wantErr)
			assert.Empty(t, stdout)
			for _, call := range sbURIs(*fake.seen) {
				assert.True(t, strings.HasSuffix(call, "/api/account:login/"), "nothing is changed for a mistake, yet %s was called", call)
			}
		})
	}

	_, err := run(t, "", "splunkbase", "publish")
	assert.ErrorContains(t, err, "accepts 1 arg(s), received 0")
}

func TestSBReadPublishFile(t *testing.T) {
	path := writeFile(t, "splunkbase.yaml", `
app: 1234
name: My App
categories: [9, 29]
contains_encrypted_code: false
encrypted_code_questionnaire: {is_free: true}
release:
  CIM_versions: ["5.x"]
`)
	opts, err := sbReadPublishFile(path)
	require.NoError(t, err)

	assert.Equal(t, splunkbase.PublishOptions{
		App:  "1234",
		Name: "My App",
		Listing: map[string]any{
			"categories":                   []any{9, 29},
			"contains_encrypted_code":      false,
			"encrypted_code_questionnaire": map[string]any{"is_free": true},
		},
		Release: map[string]any{"CIM_versions": []any{"5.x"}},
	}, opts)

	empty, err := sbReadPublishFile(writeFile(t, "empty.yaml", ""))
	require.NoError(t, err)
	assert.Empty(t, empty.Name)
	assert.Empty(t, empty.Listing)
}
