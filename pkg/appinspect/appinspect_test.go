package appinspect

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const reportJSON = `{"reports":[{"groups":[{"checks":[
	{"name":"check_b","result":"failure","messages":[{"message":"b is broken"}]},
	{"name":"check_ok","result":"success","messages":[]},
	{"name":"check_a","result":"failure","messages":[{"message":"a is broken"}]}
]}]}]}`

// fakeAPI is an in-memory AppInspect API. The zero value accepts the
// credentials user/pass and reports a clean validation.
type fakeAPI struct {
	loginFailures  int      // 500 responses before login succeeds
	statuses       []string // status per poll; SUCCESS once exhausted
	errors         int
	failures       int
	htmlReportCode int // status of the HTML report, 200 if zero

	logins, polls atomic.Int32
	upload        struct{ filename, content, included, excluded string }
}

func (f *fakeAPI) handler(t *testing.T) http.Handler {
	authorized := func(w http.ResponseWriter, r *http.Request) bool {
		if r.Header.Get("Authorization") == "bearer tok" {
			return true
		}
		w.WriteHeader(http.StatusUnauthorized)
		return false
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		if user, pass, _ := r.BasicAuth(); user != "user" || pass != "pass" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if int(f.logins.Add(1)) <= f.loginFailures {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"msg":"try again"}`)
			return
		}
		fmt.Fprint(w, `{"data":{"token":"tok"}}`)
	})
	mux.HandleFunc("POST /app/validate", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(w, r) {
			return
		}
		file, header, err := r.FormFile("app_package")
		if !assert.NoError(t, err) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		content, _ := io.ReadAll(file)
		f.upload.filename = header.Filename
		f.upload.content = string(content)
		f.upload.included = r.FormValue("included_tags")
		f.upload.excluded = r.FormValue("excluded_tags")
		fmt.Fprint(w, `{"request_id":"req-1"}`)
	})
	mux.HandleFunc("GET /app/validate/status/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(w, r) {
			return
		}
		status := StatusSuccess
		if n := int(f.polls.Add(1)); n <= len(f.statuses) {
			status = f.statuses[n-1]
		}
		fmt.Fprintf(w, `{"status":%q,"info":{"error":%d,"failure":%d}}`, status, f.errors, f.failures)
	})
	mux.HandleFunc("GET /app/report/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(w, r) {
			return
		}
		if r.Header.Get("Content-Type") == "application/json" {
			fmt.Fprint(w, reportJSON)
			return
		}
		if f.htmlReportCode != 0 {
			w.WriteHeader(f.htmlReportCode)
			return
		}
		fmt.Fprint(w, "<html>report</html>")
	})
	return mux
}

// run executes Run against api from a temp directory holding an app package
// and, if expect is non-nil, an expect file. It returns the directory and the
// progress log.
func run(t *testing.T, api *fakeAPI, expect *string, mutate func(*Options)) (dir, logs string, err error) {
	t.Helper()
	srv := httptest.NewServer(api.handler(t))
	t.Cleanup(srv.Close)

	dir = t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "app.tgz"), []byte("package-bytes"), 0o644))
	if expect != nil {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "expect.yaml"), []byte(*expect), 0o644))
	}

	var log strings.Builder
	client := New(
		WithEndpoints(srv.URL+"/login", srv.URL+"/app"),
		WithLogf(func(format string, args ...any) { fmt.Fprintf(&log, format+"\n", args...) }),
	)
	client.sleep = func(context.Context, time.Duration) error { return nil }

	opts := Options{
		AppPath:        filepath.Join(dir, "app.tgz"),
		Username:       "user",
		Password:       "pass",
		HTMLReportPath: filepath.Join(dir, "report.html"),
		ExpectPath:     filepath.Join(dir, "expect.yaml"),
	}
	if mutate != nil {
		mutate(&opts)
	}
	err = Run(t.Context(), client, opts)
	return dir, log.String(), err
}

func TestRun_CleanValidation(t *testing.T) {
	api := &fakeAPI{}
	dir, logs, err := run(t, api, nil, func(o *Options) {
		o.Tags = Tags{Included: "cloud", Excluded: "deprecated"}
	})
	require.NoError(t, err)

	assert.Equal(t, "app.tgz", api.upload.filename)
	assert.Equal(t, "package-bytes", api.upload.content)
	assert.Equal(t, "cloud", api.upload.included)
	assert.Equal(t, "deprecated", api.upload.excluded)

	html, err := os.ReadFile(filepath.Join(dir, "report.html"))
	require.NoError(t, err)
	assert.Equal(t, "<html>report</html>", string(html))
	assert.Contains(t, logs, "AppInspect validation completed successfully")
}

func TestRun_RetriesLoginAndPollsUntilSuccess(t *testing.T) {
	api := &fakeAPI{loginFailures: 2, statuses: []string{"PREPARING", "PROCESSING"}}
	_, logs, err := run(t, api, nil, nil)
	require.NoError(t, err)

	assert.EqualValues(t, 3, api.logins.Load())
	assert.EqualValues(t, 3, api.polls.Load())
	assert.Contains(t, logs, "status 500: try again")
	assert.Contains(t, logs, `validation status is "PROCESSING", want "SUCCESS"`)
}

func TestRun_LoginGivesUpAfterThreeAttempts(t *testing.T) {
	api := &fakeAPI{loginFailures: 10}
	_, _, err := run(t, api, nil, nil)

	assert.ErrorContains(t, err, "login failed: giving up after 3 attempts: status 500: try again")
	assert.EqualValues(t, 3, api.logins.Load())
}

func TestRun_BadCredentialsAreNotRetried(t *testing.T) {
	api := &fakeAPI{}
	_, _, err := run(t, api, nil, func(o *Options) { o.Password = "wrong" })

	assert.ErrorIs(t, err, ErrUnauthorized)
	assert.EqualValues(t, 0, api.logins.Load())
}

func TestRun_MissingAppPackageFailsBeforeLogin(t *testing.T) {
	api := &fakeAPI{}
	_, _, err := run(t, api, nil, func(o *Options) { o.AppPath += ".missing" })

	assert.ErrorIs(t, err, os.ErrNotExist)
	assert.EqualValues(t, 0, api.logins.Load())
}

func TestRun_HTMLReportFailureIsOnlyAWarning(t *testing.T) {
	api := &fakeAPI{htmlReportCode: http.StatusInternalServerError}
	dir, logs, err := run(t, api, nil, nil)
	require.NoError(t, err)

	assert.Contains(t, logs, "Warning: failed to download HTML report")
	assert.NoFileExists(t, filepath.Join(dir, "report.html"))
}

func TestRun_ExpectedFailures(t *testing.T) {
	tests := []struct {
		name    string
		expect  *string // nil: no expect file
		wantErr string  // empty: Run succeeds
	}{
		{name: "match", expect: new("check_a: reason\ncheck_b: reason\n")},
		{name: "unexpected failure", expect: new("check_a: reason\n"), wantErr: "don't match"},
		{name: "expected check did not fail", expect: new("check_a:\ncheck_b:\ncheck_c:\n"), wantErr: "don't match"},
		{name: "empty expect file", expect: new(""), wantErr: "don't match"},
		{name: "no expect file", wantErr: "not found"},
		{name: "invalid expect file", expect: new("- a\n- b\n"), wantErr: "failed to read expect file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, logs, err := run(t, &fakeAPI{failures: 2}, tt.expect, nil)

			assert.Contains(t, logs, "Failed AppInspect check for name: check_a")
			assert.Contains(t, logs, "\t* a is broken")
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestWaitForResult_StopsWhenContextIsCancelled(t *testing.T) {
	api := &fakeAPI{statuses: []string{"PROCESSING", "PROCESSING", "PROCESSING"}}
	srv := httptest.NewServer(api.handler(t))
	t.Cleanup(srv.Close)

	ctx, cancel := context.WithCancel(t.Context())
	client := New(WithEndpoints(srv.URL+"/login", srv.URL+"/app"))
	client.token = "tok"
	client.sleep = func(ctx context.Context, _ time.Duration) error {
		cancel()
		return ctx.Err()
	}

	_, err := client.WaitForResult(ctx, "req-1")
	assert.ErrorIs(t, err, context.Canceled)
	assert.EqualValues(t, 1, api.polls.Load())
}

func TestReadExpected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "expect.yaml")
	require.NoError(t, os.WriteFile(path, []byte("check_b:\n  comment: known\ncheck_a: ok\n"), 0o644))

	expected, err := ReadExpected(path)
	require.NoError(t, err)
	assert.Equal(t, []string{"check_a", "check_b"}, expected)
}
