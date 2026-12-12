package splunkbase

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// publishAPI is a Splunkbase that keeps just enough state for Publish: the
// account's apps and what was done to them. Its replies have the shape of the
// live API's.
type publishAPI struct {
	apps       string   // the account's apps, as whoami lists them
	drafts     string   // those of them that are drafts
	releases   string   // the releases of the app published to
	missing    []string // fields the draft still needs
	validation string   // reply to the validation poll, a pass when empty

	calls  []string          // "METHOD path" of every request, in order
	bodies map[string]string // body of the requests that carry one, by "METHOD path"
}

func (f *publishAPI) client(t *testing.T) *Client {
	t.Helper()
	storageURL, _ := fakeStorage(t, http.StatusNoContent)
	f.bodies = map[string]string{}
	reply := func(w http.ResponseWriter, format string, args ...any) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, format, args...)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v2/whoami/", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, `{"id":1,"username":"someone","apps":%s,"apps_drafts":%s}`, cmpOr(f.apps, "[]"), cmpOr(f.drafts, "[]"))
	})
	mux.HandleFunc("POST /api/v2/apps/", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, `{"id":10895,"name":"My App","support":"not_supported"}`)
	})
	mux.HandleFunc("GET /api/v2/apps/{app}/", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("app") == "missing" {
			w.WriteHeader(http.StatusNotFound)
			reply(w, `{"detail":"No App matches the given query."}`)
			return
		}
		reply(w, `{"id":10891,"app_id":"my_app","app_name":"My App"}`)
	})
	mux.HandleFunc("GET /api/v2/agreement/", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, `{"agreement":{"id":35,"version_string":"1.2","content":"..."}}`)
	})
	mux.HandleFunc("GET /api/v2/apps/{app}/agreements/", func(w http.ResponseWriter, _ *http.Request) { reply(w, `[]`) })
	mux.HandleFunc("POST /api/v2/apps/{app}/agreements/35/owner_accept/", func(http.ResponseWriter, *http.Request) {})
	mux.HandleFunc("GET /api/v2/apps/{app}/releases/", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, `{"total":1,"results":%s}`, cmpOr(f.releases, "[]"))
	})
	mux.HandleFunc("DELETE /api/v2/apps/{app}/releases/{release}/", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/v2/presigned_url/", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, `{"url":%q,"fields":{"key":"media/uploaded/abc.tgz"}}`, storageURL)
	})
	mux.HandleFunc("POST /api/v2/apps/{app}/upload/", func(w http.ResponseWriter, _ *http.Request) { reply(w, `{"id":70552}`) })
	mux.HandleFunc("GET /api/v2/apps/validation/70552/", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, "%s", cmpOr(f.validation, `{"result":"Pass","details":{}}`))
	})
	mux.HandleFunc("GET /api/v2/apps/{app}/packages/70552/", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, `{"app_id":10895,"status":"pass","is_uploaded":true,"release_id":126421,"errors":[]}`)
	})
	mux.HandleFunc("PATCH /api/v2/apps/{app}/", func(w http.ResponseWriter, _ *http.Request) { reply(w, `{"id":10895}`) })
	mux.HandleFunc("PATCH /api/v2/apps/{app}/releases/126421/", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, `{"id":126421}`)
	})
	mux.HandleFunc("GET /api/v2/apps/{app}/required_fields/", func(w http.ResponseWriter, _ *http.Request) {
		missing := "[]"
		if len(f.missing) > 0 {
			missing = `["` + strings.Join(f.missing, `","`) + `"]`
		}
		reply(w, `{"required_fields":["name","draft_package"],"missing_fields":%s}`, missing)
	})
	mux.HandleFunc("POST /api/v2/apps/{app}/submit/", func(w http.ResponseWriter, _ *http.Request) { reply(w, `{}`) })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Method + " " + strings.TrimPrefix(r.URL.Path, "/api/v2")
		f.calls = append(f.calls, key)
		if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
			body, _ := io.ReadAll(r.Body)
			f.bodies[key] = string(body)
		}
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)

	client := New(WithBaseURL(srv.URL))
	client.sleep = func(context.Context, time.Duration) error { return nil }
	return client
}

func cmpOr(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

// publish runs Publish with a package on disk and returns its progress too.
func (f *publishAPI) publish(t *testing.T, o PublishOptions) (*PublishResult, string, error) {
	t.Helper()
	var progress strings.Builder
	o.Package = writePackage(t)
	o.Logf = func(format string, args ...any) { fmt.Fprintf(&progress, format+"\n", args...) }
	result, err := f.client(t).Publish(t.Context(), o)
	return result, progress.String(), err
}

func TestPublish_NewApp(t *testing.T) {
	api := &publishAPI{}
	result, progress, err := api.publish(t, PublishOptions{
		Name:            "My App",
		Listing:         map[string]any{"app_type": "addon", "categories": []any{9}},
		Release:         map[string]any{"release_notes": "First release.", "product_versions": []any{"10.4"}},
		AcceptAgreement: true,
		Submit:          true,
	})
	require.NoError(t, err)

	assert.Equal(t, &PublishResult{
		App: "10895", Created: true, Package: "70552", Release: "126421", Validation: "Pass", Submitted: true,
	}, result)
	assert.Equal(t, []string{
		"GET /whoami/",
		"POST /apps/", // the account has no app of that name: a draft is created
		"GET /agreement/",
		"GET /apps/10895/agreements/",
		"POST /apps/10895/agreements/35/owner_accept/",
		"GET /apps/10895/releases/",
		"POST /presigned_url/",
		"POST /apps/10895/upload/",
		"GET /apps/validation/70552/",
		"GET /apps/10895/packages/70552/",
		"PATCH /apps/10895/",
		"PATCH /apps/10895/releases/126421/",
		"GET /apps/10895/required_fields/",
		"POST /apps/10895/submit/",
	}, api.calls)
	assert.JSONEq(t, `{"app_type":"addon","categories":[9]}`, api.bodies["PATCH /apps/10895/"],
		"the name was given at creation and is not sent again")
	assert.JSONEq(t, `{"release_notes":"First release.","product_versions":["10.4"]}`, api.bodies["PATCH /apps/10895/releases/126421/"])

	for _, line := range []string{
		`Created the draft app 10895, "My App"`,
		"Accepted the Splunk Developer Agreement 1.2 for app 10895",
		"Uploaded package 70552, waiting for its validation",
		"The package passed validation and is release 126421",
		"Set the listing details: app_type, categories",
		"Set the release details: product_versions, release_notes",
		"Submitted app 10895 for publication",
	} {
		assert.Contains(t, progress, line)
	}
}

// A draft holds one release: the live API answers a second package with 409.
func TestPublish_ExistingDraftHasItsReleaseReplaced(t *testing.T) {
	api := &publishAPI{
		apps:     `[{"id":10891,"name":"Other","draft":false},{"id":10895,"name":"My App","draft":true}]`,
		drafts:   `[{"id":10895,"name":"My App","draft":true}]`,
		releases: `[{"release_id":126420,"release_name":"1.0.0"}]`,
		missing:  []string{"categories", "license_name"},
	}
	result, progress, err := api.publish(t, PublishOptions{Name: "My App"})
	require.NoError(t, err)

	assert.Equal(t, &PublishResult{
		App: "10895", Package: "70552", Release: "126421", Validation: "Pass",
		Draft: true, Missing: []string{"categories", "license_name"},
	}, result, "without Submit the draft stays one, and what it still needs is reported")
	assert.Equal(t, []string{
		"GET /whoami/",
		"GET /apps/10895/releases/",
		"DELETE /apps/10895/releases/126420/",
		"POST /presigned_url/",
		"POST /apps/10895/upload/",
		"GET /apps/validation/70552/",
		"GET /apps/10895/packages/70552/",
		"GET /apps/10895/required_fields/",
	}, api.calls, "no app is created, no agreement accepted, nothing set, nothing submitted")
	assert.Contains(t, progress, `Publishing to app 10895, "My App"`)
	assert.Contains(t, progress, "Removed release 1.0.0 of the draft, to replace it")
}

func TestPublish_DraftThatIsNotComplete(t *testing.T) {
	api := &publishAPI{
		apps:    `[{"id":10895,"name":"My App","draft":true}]`,
		drafts:  `[{"id":10895,"name":"My App","draft":true}]`,
		missing: []string{"categories", "license_name"},
	}
	result, _, err := api.publish(t, PublishOptions{Name: "My App", Submit: true})

	assert.EqualError(t, err, "the draft cannot be submitted yet, it still needs: categories, license_name")
	assert.NotContains(t, api.calls, "POST /apps/10895/submit/")
	require.NotNil(t, result)
	assert.True(t, result.Draft)
	assert.False(t, result.Submitted)
	assert.Equal(t, "126421", result.Release, "the package was uploaded all the same")
}

func TestPublish_PublishedApp(t *testing.T) {
	api := &publishAPI{apps: `[{"id":10891,"name":"My App","draft":false}]`, releases: `[{"release_id":1,"release_name":"1.0.0"}]`}
	result, _, err := api.publish(t, PublishOptions{
		App: "my_app", Name: "My Renamed App", Listing: map[string]any{"support": "developer"}, Submit: true,
	})
	require.NoError(t, err)

	assert.Equal(t, &PublishResult{App: "10891", Package: "70552", Release: "126421", Validation: "Pass"}, result)
	assert.Equal(t, []string{
		"GET /whoami/",
		"GET /apps/my_app/", // the ID in the file may be the app's name; the number is used from here on
		"POST /presigned_url/",
		"POST /apps/10891/upload/",
		"GET /apps/validation/70552/",
		"GET /apps/10891/packages/70552/",
		"PATCH /apps/10891/",
	}, api.calls, "its releases are kept and it is not submitted again")
	assert.JSONEq(t, `{"support":"developer","name":"My Renamed App"}`, api.bodies["PATCH /apps/10891/"],
		"with the app named by ID, the name is a detail to set")
}

func TestPublish_RejectedPackage(t *testing.T) {
	api := &publishAPI{
		apps:       `[{"id":10891,"name":"My App","draft":false}]`,
		validation: `{"result":"Fail","details":{"failures":["The \"id\" field found in app.conf is already in use by another application"]}}`,
	}
	result, _, err := api.publish(t, PublishOptions{Name: "My App", Listing: map[string]any{"support": "developer"}})

	assert.EqualError(t, err, `the package failed validation: The "id" field found in app.conf is already in use by another application`)
	require.NotNil(t, result)
	assert.Equal(t, "Fail", result.Validation)
	assert.Equal(t, []string{`The "id" field found in app.conf is already in use by another application`}, result.Failures)
	assert.Empty(t, result.Release)
	assert.NotContains(t, api.calls, "PATCH /apps/10891/", "the listing of an app whose package was rejected is left alone")
}

func TestPublish_Refusals(t *testing.T) {
	t.Run("no app named", func(t *testing.T) {
		api := &publishAPI{}
		_, _, err := api.publish(t, PublishOptions{})
		assert.EqualError(t, err, "no app to publish to: give its ID or its name")
		assert.Empty(t, api.calls)
	})

	t.Run("misspelt listing field", func(t *testing.T) {
		api := &publishAPI{}
		_, _, err := api.publish(t, PublishOptions{Name: "My App", Listing: map[string]any{"descripton": "typo"}})
		assert.ErrorContains(t, err, `unknown field "descripton"; the fields are: license_name, contact_email`)
		assert.Empty(t, api.calls, "nothing is sent for a file with a mistake in it")
	})

	t.Run("misspelt release field", func(t *testing.T) {
		api := &publishAPI{}
		_, _, err := api.publish(t, PublishOptions{Name: "My App", Release: map[string]any{"notes": "x"}})
		assert.ErrorContains(t, err, `release: unknown field "notes"; the fields are: release_notes`)
		assert.Empty(t, api.calls)
	})

	t.Run("app that does not exist", func(t *testing.T) {
		api := &publishAPI{}
		result, _, err := api.publish(t, PublishOptions{App: "missing"})
		assert.EqualError(t, err, "app missing: splunkbase: 404 Not Found: No App matches the given query.")
		assert.Nil(t, result)
		assert.Equal(t, []string{"GET /whoami/", "GET /apps/missing/"}, api.calls)
	})
}
