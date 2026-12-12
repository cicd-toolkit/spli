package splunkbase

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// recorded is what the fake API saw of one request.
type recorded struct {
	method, path, query, contentType string
	header                           http.Header
	body                             string
	form                             map[string][]string
	files                            map[string]string // field -> "filename:content"
}

// fakeAPI records every request and answers with reply, or 200 {} when nil.
func fakeAPI(t *testing.T, reply http.HandlerFunc) (*Client, *[]recorded) {
	t.Helper()
	var seen []recorded
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := recorded{method: r.Method, path: r.URL.EscapedPath(), query: r.URL.RawQuery,
			contentType: r.Header.Get("Content-Type"), header: r.Header.Clone()}
		if strings.HasPrefix(rec.contentType, "multipart/form-data") {
			require.NoError(t, r.ParseMultipartForm(1<<20))
			rec.form = r.MultipartForm.Value
			rec.files = map[string]string{}
			for field, headers := range r.MultipartForm.File {
				f, err := headers[0].Open()
				require.NoError(t, err)
				content, _ := io.ReadAll(f)
				rec.files[field] = headers[0].Filename + ":" + string(content)
			}
		} else {
			body, _ := io.ReadAll(r.Body)
			rec.body = string(body)
		}
		seen = append(seen, rec)

		if reply != nil {
			reply(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{}`)
	}))
	t.Cleanup(srv.Close)
	return New(WithBaseURL(srv.URL)), &seen
}

func endpoint(t *testing.T, group, name string) Endpoint {
	t.Helper()
	ep, ok := Lookup(group, name)
	require.True(t, ok, "no endpoint %q %q", group, name)
	return ep
}

func TestCatalogueMatchesTheDocumentedAPI(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "documented_endpoints.txt"))
	require.NoError(t, err)
	documented := strings.Split(strings.TrimSpace(string(data)), "\n")

	var catalogue []string
	names := map[string]bool{}
	for _, ep := range Endpoints() {
		catalogue = append(catalogue, ep.Method+" "+apiPrefix+ep.Path)

		key := ep.Group + "/" + ep.Name
		assert.False(t, names[key], "duplicate endpoint name %s", key)
		names[key] = true

		assert.NotEmpty(t, ep.Summary, key)
		assert.Equal(t, ep.Encoding != NoBody, len(ep.Body) > 0, "%s: body fields and encoding disagree", key)

		params := map[string]bool{}
		for _, p := range append(ep.Query, ep.Body...) {
			lower := strings.ToLower(p.Name)
			assert.False(t, params[lower], "%s: duplicate parameter %s", key, p.Name)
			params[lower] = true
		}
	}

	assert.ElementsMatch(t, documented, catalogue)
	assert.Len(t, catalogue, 65)
}

func TestCall_BuildsPathAndQuery(t *testing.T) {
	client, seen := fakeAPI(t, nil)

	_, err := client.Call(t.Context(), endpoint(t, "app", "list"), Request{Query: map[string]any{
		"query":      "aws s3",
		"categories": []string{"security", "it_ops"},
		"ids":        []int{742, 833},
		"limit":      5,
	}})
	require.NoError(t, err)
	_, err = client.Call(t.Context(), endpoint(t, "release", "validation-status"),
		Request{PathArgs: []string{"my app", "1.0.0"}})
	require.NoError(t, err)

	require.Len(t, *seen, 2)
	list, status := (*seen)[0], (*seen)[1]
	assert.Equal(t, "GET", list.method)
	assert.Equal(t, "/api/v2/apps/", list.path)
	assert.Equal(t, "categories=security%2Cit_ops&ids=742%2C833&limit=5&query=aws+s3", list.query)
	assert.Empty(t, list.body)
	assert.Equal(t, "/api/v2/apps/my%20app/releases/1.0.0/validation_status/", status.path)
}

func TestCall_RejectsWrongPathArguments(t *testing.T) {
	client, seen := fakeAPI(t, nil)

	_, err := client.Call(t.Context(), endpoint(t, "release", "delete"), Request{PathArgs: []string{"app"}})
	assert.ErrorContains(t, err, "needs 2 path argument(s)")
	_, err = client.Call(t.Context(), endpoint(t, "app", "get"), Request{PathArgs: []string{""}})
	assert.ErrorContains(t, err, "app_id is empty")
	assert.Empty(t, *seen)
}

func TestCall_JSONBody(t *testing.T) {
	client, seen := fakeAPI(t, nil)

	_, err := client.Call(t.Context(), endpoint(t, "release", "update"), Request{
		PathArgs: []string{"my_app", "1.0.0"},
		Body: map[string]any{
			"public":           false,
			"CIM_versions":     []string{"4.x", "5.x"},
			"schedule_release": nil,
		},
	})
	require.NoError(t, err)
	// A JSON endpoint called without fields still sends an object.
	_, err = client.Call(t.Context(), endpoint(t, "app", "archive"), Request{PathArgs: []string{"my_app"}})
	require.NoError(t, err)

	update, archive := (*seen)[0], (*seen)[1]
	assert.Equal(t, "PATCH", update.method)
	assert.Equal(t, "application/json", update.contentType)
	assert.JSONEq(t, `{"public":false,"CIM_versions":["4.x","5.x"],"schedule_release":null}`, update.body)
	assert.Equal(t, `{}`, archive.body)
}

func TestCall_MultipartBody(t *testing.T) {
	client, seen := fakeAPI(t, nil)
	icon := filepath.Join(t.TempDir(), "icon.png")
	require.NoError(t, os.WriteFile(icon, []byte("png-bytes"), 0o644))

	_, err := client.Call(t.Context(), endpoint(t, "icon", "upload"),
		Request{PathArgs: []string{"my_app"}, Body: map[string]any{"file": icon}})
	require.NoError(t, err)
	_, err = client.Call(t.Context(), endpoint(t, "app", "create"), Request{Body: map[string]any{
		"name":                         "My App",
		"draft":                        true,
		"categories":                   []int{3, 7},
		"encrypted_code_questionnaire": json.RawMessage(`{"is_free":true}`),
	}})
	require.NoError(t, err)

	upload, create := (*seen)[0], (*seen)[1]
	assert.Equal(t, map[string]string{"file": "icon.png:png-bytes"}, upload.files)
	assert.Equal(t, map[string][]string{
		"name":                         {"My App"},
		"draft":                        {"true"},
		"categories":                   {"3", "7"},
		"encrypted_code_questionnaire": {`{"is_free":true}`},
	}, create.form)
}

func TestCall_MissingUploadFile(t *testing.T) {
	client, seen := fakeAPI(t, nil)

	_, err := client.Call(t.Context(), endpoint(t, "icon", "upload"),
		Request{PathArgs: []string{"my_app"}, Body: map[string]any{"file": "does-not-exist.png"}})
	assert.ErrorIs(t, err, os.ErrNotExist)
	assert.Empty(t, *seen)
}

func TestCall_APIErrors(t *testing.T) {
	tests := []struct {
		name            string
		status          int
		body            string
		wantMessage     string
		unauthenticated bool
	}{
		{"no session", 401, `{"detail":"Authentication credentials were not provided."}`, "Authentication credentials were not provided.", true},
		{"no session as 403", 403, `{"detail":"Authentication credentials were not provided."}`, "Authentication credentials were not provided.", true},
		{"no permission", 403, `{"message":"You do not have permission to perform this action."}`, "You do not have permission to perform this action.", false},
		{"locked", 423, `{"error":"Report is not ready"}`, "Report is not ready", false},
		{"field errors", 400, `{"categories":["Select a valid choice."]}`, `{"categories":["Select a valid choice."]}`, false},
		{"rejected write", 403, `{"errors": "Warning! Unable to process the request. Try to clear cookies."}`, "Warning! Unable to process the request. Try to clear cookies.", false},
		{"conflict", 409, `{"errors":"Only one release is allowed for a draft app."}`, "Only one release is allowed for a draft app.", false},
		{"errors by field", 400, `{"errors":{"name":["taken"]}}`, `{"errors":{"name":["taken"]}}`, false},
		{"empty body", 500, ``, "no details", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				fmt.Fprint(w, tt.body)
			})

			_, err := client.Call(t.Context(), endpoint(t, "", "whoami"), Request{})

			var apiErr *APIError
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.status, apiErr.StatusCode)
			assert.Equal(t, tt.wantMessage, apiErr.Message)
			assert.Equal(t, tt.unauthenticated, apiErr.Unauthenticated())
		})
	}
}

func TestLogin_SessionIsSentOnLaterCalls(t *testing.T) {
	client, seen := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == loginPath {
			http.SetCookie(w, &http.Cookie{Name: "sessionid", Value: "sess", Path: "/"})
			http.SetCookie(w, &http.Cookie{Name: "csrf_splunkbase_token", Value: "csrf", Path: "/"})
			fmt.Fprint(w, `<feed xmlns="http://www.w3.org/2005/Atom"><title>Authentication Token</title><id>tok-123</id></feed>`)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	require.NoError(t, client.Login(t.Context(), "user", "p&ss word"))
	_, err := client.Call(t.Context(), endpoint(t, "", "whoami"), Request{})
	require.NoError(t, err)
	_, err = client.Call(t.Context(), endpoint(t, "app", "submit"), Request{PathArgs: []string{"my_app"}})
	require.NoError(t, err)

	login, read, write := (*seen)[0], (*seen)[1], (*seen)[2]
	assert.Equal(t, "POST", login.method)
	assert.Equal(t, "password=p%26ss+word&username=user", login.body)

	for _, call := range []recorded{read, write} {
		assert.Equal(t, "tok-123", call.header.Get("X-Auth-Token"))
		assert.Contains(t, call.header.Get("Cookie"), "sessionid=sess")
	}
	// Splunkbase rejects a write that lacks either of these two headers.
	assert.Empty(t, read.header.Get("X-CSRFToken"), "read-only calls need no CSRF token")
	assert.Equal(t, "csrf", write.header.Get("X-CSRFToken"))
	assert.NotEmpty(t, write.header.Get("Referer"))
}

func TestLogin_Failures(t *testing.T) {
	rejected, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, `{"detail":"Incorrect username or password."}`)
	})
	assert.ErrorContains(t, rejected.Login(t.Context(), "user", "bad"), "Incorrect username or password.")

	noSession, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "ok") })
	assert.ErrorContains(t, noSession.Login(t.Context(), "user", "pass"), "neither a token nor a session cookie")
}

func TestWithCookie_SendsTheSuppliedSession(t *testing.T) {
	anonymous, seen := fakeAPI(t, nil)
	client := New(WithBaseURL(anonymous.baseURL), WithCookie("sessionid=browser; csrftoken=abc"))

	_, err := client.Call(t.Context(), endpoint(t, "app", "submit"), Request{PathArgs: []string{"my_app"}})
	require.NoError(t, err)

	call := (*seen)[0]
	assert.Equal(t, "sessionid=browser; csrftoken=abc", call.header.Get("Cookie"))
	assert.Equal(t, "abc", call.header.Get("X-CSRFToken"))
}

func TestDownload_FollowsRedirectWithoutLeakingTheSession(t *testing.T) {
	var cdnHeader http.Header
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cdnHeader = r.Header.Clone()
		fmt.Fprint(w, "package-bytes")
	}))
	t.Cleanup(cdn.Close)

	client, seen := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == loginPath {
			http.SetCookie(w, &http.Cookie{Name: "sessionid", Value: "sess", Path: "/"})
			fmt.Fprint(w, `<feed><id>tok-123</id></feed>`)
			return
		}
		http.Redirect(w, r, cdn.URL+"/files/../files/my_app_100.tgz?sig=abc", http.StatusFound)
	})
	require.NoError(t, client.Login(t.Context(), "user", "pass"))

	dir := t.TempDir()
	previous, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() { _ = os.Chdir(previous) })

	in := Request{PathArgs: []string{"my_app", "1.0.0"}, Query: map[string]any{"lead": "true"}}
	named, err := client.Download(t.Context(), in, "")
	require.NoError(t, err)
	explicit, err := client.Download(t.Context(), in, filepath.Join(dir, "out.tgz"))
	require.NoError(t, err)

	assert.Equal(t, "my_app_100.tgz", named)
	assert.Equal(t, filepath.Join(dir, "out.tgz"), explicit)
	for _, path := range []string{filepath.Join(dir, named), explicit} {
		content, err := os.ReadFile(path)
		require.NoError(t, err)
		assert.Equal(t, "package-bytes", string(content))
	}

	assert.Equal(t, "lead=true", (*seen)[1].query)
	assert.Empty(t, cdnHeader.Get("X-Auth-Token"))
	assert.Empty(t, cdnHeader.Get("Cookie"))
}

func TestDownload_RequiresARedirect(t *testing.T) {
	client, _ := fakeAPI(t, nil)

	_, err := client.Download(t.Context(), Request{PathArgs: []string{"my_app", "1.0.0"}}, "")
	assert.ErrorContains(t, err, "expected a redirect")
}
