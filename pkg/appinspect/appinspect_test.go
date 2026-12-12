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

// The replies below are the ones the real API gave, shortened.
const (
	loginReply   = `{"data":{"groups":[],"token":"tok","user":{"email":"e","name":"n","username":"user"}},"msg":"Successfully authenticated user and assigned a token","status":"success","status_code":200}`
	badLogin     = `{"errors":"oauth2: cannot fetch token: 400 Bad Request","msg":"Failed to authenticate user","status":"error","status_code":400}`
	submitReply  = `{"request_id":"req-1","message":"Validation request submitted.","links":[{"href":"/v1/app/validate/status/req-1","rel":"status"}]}`
	badPackage   = `{"error_code":"invalid_app_package","message":"Unable to process package."}`
	badToken     = `{"code":"Unauthorized","description":"Failed to decrypt the token or your token has expired.","error_code":"unauthorized"}`
	processing   = `{"request_id":"req-1","links":[],"status":"PROCESSING"}`
	failedStatus = `{"request_id":"req-1","links":[],"status":"ERROR"}`
	reportJSON   = `{"request_id":"req-1","reports":[{"app_name":"spli bad app","groups":[{"checks":[
		{"name":"check_version_is_valid_semver","result":"failure","messages":[{"result":"failure","message":"The version attribute must be specified.\nFile: default/app.conf","message_filename":"default/app.conf","message_line":8}]},
		{"name":"check_ok","result":"success","messages":[]},
		{"name":"check_kos_are_accessible","result":"warning","messages":[{"message":"only a warning"}]},
		{"name":"check_that_app_passes_slim_validation_for_cloud","result":"failure","messages":[{"message":"This app failed slim validation."}]},
		{"name":"check_that_crashed","result":"error","messages":[{"message":"the check itself broke"}]}
	]}]}]}`
)

func finished(errors, failures int) string {
	return fmt.Sprintf(`{"request_id":"req-1","links":[],"status":"SUCCESS","info":{"error":%d,"failure":%d,"skipped":1,"not_applicable":179,"warning":2,"manual_check":0,"success":70,"future_failure":0}}`, errors, failures)
}

// fakeAPI is an in-memory AppInspect API. The zero value accepts the
// credentials user/pass and reports a clean validation at the first check.
type fakeAPI struct {
	loginFailures  int      // 500 replies before login succeeds
	statuses       []string // reply per status check; the last one repeats
	statusFailures int      // 503 replies before the status is served
	submitCode     int      // status of the submission, 200 if zero
	htmlReportCode int      // status of the HTML report, 200 if zero

	logins, polls atomic.Int32
	upload        struct{ filename, content, included, excluded string }
}

func (f *fakeAPI) handler(t *testing.T) http.Handler {
	authorized := func(w http.ResponseWriter, r *http.Request) bool {
		if r.Header.Get("Authorization") == "bearer tok" {
			return true
		}
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprint(w, badToken)
		return false
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		if user, pass, _ := r.BasicAuth(); user != "user" || pass != "pass" {
			w.WriteHeader(http.StatusBadRequest) // not 401: that is what the real login does
			fmt.Fprint(w, badLogin)
			return
		}
		if int(f.logins.Add(1)) <= f.loginFailures {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"msg":"try again"}`)
			return
		}
		fmt.Fprint(w, loginReply)
	})
	mux.HandleFunc("POST /app/validate", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(w, r) {
			return
		}
		if f.submitCode != 0 {
			w.WriteHeader(f.submitCode)
			fmt.Fprint(w, badPackage)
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
		fmt.Fprint(w, submitReply)
	})
	mux.HandleFunc("GET /app/validate/status/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(w, r) {
			return
		}
		n := int(f.polls.Add(1))
		if n <= f.statusFailures {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		statuses := f.statuses
		if len(statuses) == 0 {
			statuses = []string{finished(0, 0)}
		}
		fmt.Fprint(w, statuses[min(n-f.statusFailures, len(statuses))-1])
	})
	mux.HandleFunc("GET /app/report/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !authorized(w, r) {
			return
		}
		// The real API picks the format from the request's Content-Type.
		if r.Header.Get("Content-Type") != "text/html" {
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

// run is the outcome of one Run against a fakeAPI.
type run struct {
	dir     string // holds the package, the report and the expect file
	logs    string // progress
	details string // progress reported only on request
	waits   []time.Duration
	status  *Status
	err     error
}

// start executes Run against api from a temp directory holding an app package
// and, if expect is non-nil, an expect file.
func start(t *testing.T, api *fakeAPI, expect *string, mutate func(*Options)) run {
	t.Helper()
	srv := httptest.NewServer(api.handler(t))
	t.Cleanup(srv.Close)

	r := run{dir: t.TempDir()}
	require.NoError(t, os.WriteFile(filepath.Join(r.dir, "app.tgz"), []byte("package-bytes"), 0o644))
	if expect != nil {
		require.NoError(t, os.WriteFile(filepath.Join(r.dir, "expect.yaml"), []byte(*expect), 0o644))
	}

	var logs, details strings.Builder
	client := New(
		WithEndpoints(srv.URL+"/login", srv.URL+"/app"),
		WithLogf(func(format string, args ...any) { fmt.Fprintf(&logs, format+"\n", args...) }),
		WithDebugf(func(format string, args ...any) { fmt.Fprintf(&details, format+"\n", args...) }),
	)
	client.sleep = func(_ context.Context, d time.Duration) error {
		r.waits = append(r.waits, d.Round(time.Second))
		return nil
	}

	opts := Options{
		AppPath:        filepath.Join(r.dir, "app.tgz"),
		Username:       "user",
		Password:       "pass",
		HTMLReportPath: filepath.Join(r.dir, "report.html"),
		ExpectPath:     filepath.Join(r.dir, "expect.yaml"),
	}
	if mutate != nil {
		mutate(&opts)
	}
	r.status, r.err = Run(t.Context(), client, opts)
	r.logs, r.details = logs.String(), details.String()
	return r
}

func TestRun_CleanValidation(t *testing.T) {
	api := &fakeAPI{}
	r := start(t, api, nil, func(o *Options) {
		o.Tags = Tags{Included: "cloud,private_app", Excluded: "deprecated"}
	})
	require.NoError(t, r.err)

	assert.Equal(t, "app.tgz", api.upload.filename)
	assert.Equal(t, "package-bytes", api.upload.content)
	assert.Equal(t, "cloud,private_app", api.upload.included)
	assert.Equal(t, "deprecated", api.upload.excluded)

	html, err := os.ReadFile(filepath.Join(r.dir, "report.html"))
	require.NoError(t, err)
	assert.Equal(t, "<html>report</html>", string(html))

	assert.Equal(t, "req-1", r.status.RequestID)
	assert.Equal(t, Info{Warning: 2, Success: 70, NotApplicable: 179, Skipped: 1}, r.status.Info)
	assert.JSONEq(t, finished(0, 0), string(r.status.Raw))

	assert.Contains(t, r.logs, "Logged in to splunk.com as user")
	assert.Contains(t, r.logs, "for validation, request req-1")
	assert.Contains(t, r.logs, "Validation finished: 0 errors, 0 failures, 2 warnings, 0 manual checks, 0 future failures; 70 passed, 179 not applicable, 1 skipped")
	assert.Contains(t, r.logs, "HTML report saved to ")
	assert.Contains(t, r.details, "Tags of the checks to run: cloud,private_app; to skip: deprecated")
	assert.Empty(t, r.waits, "a validation that is ready at the first check needs no waiting")
}

func TestRun_NoTagsAreSentUnlessGiven(t *testing.T) {
	api := &fakeAPI{}
	r := start(t, api, nil, nil)
	require.NoError(t, r.err)

	assert.Empty(t, api.upload.included)
	assert.Empty(t, api.upload.excluded)
	assert.Contains(t, r.details, "Tags of the checks to run: the default; to skip: none")
}

func TestRun_ChecksTheStatusUntilTheValidationIsDone(t *testing.T) {
	api := &fakeAPI{statuses: []string{processing, processing, processing, finished(0, 0)}}
	r := start(t, api, nil, nil)
	require.NoError(t, r.err)

	assert.EqualValues(t, 4, api.polls.Load())
	assert.Equal(t, []time.Duration{5 * time.Second, 10 * time.Second, 15 * time.Second}, r.waits,
		"most validations take seconds, so the first checks come quickly")
	assert.Contains(t, r.details, "Validation is PROCESSING; checking again in 5s")
	assert.NotContains(t, r.logs, "PROCESSING", "status checks are details")
}

func TestPollDelay_GrowsToHalfAMinute(t *testing.T) {
	assert.Equal(t, 5*time.Second, pollDelay(1))
	assert.Equal(t, 30*time.Second, pollDelay(6))
	assert.Equal(t, 30*time.Second, pollDelay(60))

	var total time.Duration
	for n := 1; n < New().poll.attempts; n++ {
		total += pollDelay(n)
	}
	assert.InDelta(t, 40, total.Minutes(), 2, "a validation gets about forty minutes")
}

func TestRun_GivesUpOnAValidationThatNeverEnds(t *testing.T) {
	api := &fakeAPI{statuses: []string{processing}}
	r := start(t, api, nil, nil)

	assert.EqualError(t, r.err, "waiting for the validation: the validation was still PROCESSING after 84 checks")
	assert.EqualValues(t, 84, api.polls.Load())
	assert.Nil(t, r.status)
}

// AppInspect reports ERROR for a package it could not validate. Waiting
// longer would not change that.
func TestRun_StopsWhenAppInspectReportsAnError(t *testing.T) {
	api := &fakeAPI{statuses: []string{processing, failedStatus, finished(0, 0)}}
	r := start(t, api, nil, nil)

	assert.EqualError(t, r.err, "waiting for the validation: AppInspect could not validate the package: status ERROR")
	assert.EqualValues(t, 2, api.polls.Load())
	assert.NoFileExists(t, filepath.Join(r.dir, "report.html"))
}

func TestRun_RetriesWhenTheServerFails(t *testing.T) {
	api := &fakeAPI{loginFailures: 2, statusFailures: 1}
	r := start(t, api, nil, nil)
	require.NoError(t, r.err)

	assert.EqualValues(t, 3, api.logins.Load())
	assert.EqualValues(t, 2, api.polls.Load())
	assert.Contains(t, r.logs, "Attempt 1 of 3 failed: status 500: try again; trying again in ")
	assert.Contains(t, r.logs, "Attempt 1 of 3 failed: status 503: unknown error; trying again in ")
}

func TestRun_LoginGivesUpAfterThreeAttempts(t *testing.T) {
	api := &fakeAPI{loginFailures: 10}
	r := start(t, api, nil, nil)

	assert.EqualError(t, r.err, "logging in to splunk.com: giving up after 3 attempts: status 500: try again")
	assert.EqualValues(t, 3, api.logins.Load())
}

// The real login answers 400 to credentials it does not accept.
func TestRun_BadCredentialsAreNotRetried(t *testing.T) {
	api := &fakeAPI{}
	r := start(t, api, nil, func(o *Options) { o.Password = "wrong" })

	assert.ErrorIs(t, r.err, ErrUnauthorized)
	assert.EqualError(t, r.err, "logging in to splunk.com: authentication failed: Failed to authenticate user")
	assert.Empty(t, r.waits)
	assert.EqualValues(t, 0, api.logins.Load())
}

func TestRun_ARefusedPackageIsNotSentAgain(t *testing.T) {
	api := &fakeAPI{submitCode: http.StatusUnprocessableEntity}
	r := start(t, api, nil, nil)

	assert.EqualError(t, r.err, "submitting the package: status 422: Unable to process package.")
	assert.Empty(t, r.waits)
	assert.EqualValues(t, 0, api.polls.Load())
}

func TestRun_MissingAppPackageFailsBeforeLogin(t *testing.T) {
	api := &fakeAPI{}
	r := start(t, api, nil, func(o *Options) { o.AppPath += ".missing" })

	assert.ErrorIs(t, r.err, os.ErrNotExist)
	assert.EqualValues(t, 0, api.logins.Load())
}

func TestRun_HTMLReportFailureIsOnlyAWarning(t *testing.T) {
	api := &fakeAPI{htmlReportCode: http.StatusNotFound}
	r := start(t, api, nil, nil)
	require.NoError(t, r.err)

	assert.Contains(t, r.logs, "Warning: the HTML report was not saved: status 404: unknown error")
	assert.NoFileExists(t, filepath.Join(r.dir, "report.html"))

	// Nor is a report that cannot be written.
	r = start(t, &fakeAPI{}, nil, func(o *Options) { o.HTMLReportPath = filepath.Join(o.HTMLReportPath, "missing", "report.html") })
	require.NoError(t, r.err)
	assert.Contains(t, r.logs, "Warning: the HTML report was not saved: ")
}

func TestRun_ExpectedFailures(t *testing.T) {
	const (
		crashed = "check_that_crashed"
		slim    = "check_that_app_passes_slim_validation_for_cloud"
		semver  = "check_version_is_valid_semver"
	)
	all := crashed + ":\n" + slim + ": known\n" + semver + ":\n  comment: known too\n"

	tests := []struct {
		name    string
		expect  *string // nil: no expect file
		wantErr string  // empty: Run succeeds
	}{
		{name: "the failed checks are the expected ones", expect: new(all)},
		{name: "a check failed that is not expected", expect: new(semver + ":\n" + crashed + ":\n"),
			wantErr: "failed but not expected: " + slim},
		{name: "an expected check did not fail", expect: new(all + "check_other:\n"),
			wantErr: "expected to fail but did not: check_other"},
		{name: "both", expect: new(semver + ":\ncheck_other:\n"),
			wantErr: "failed but not expected: " + slim + ", " + crashed + "; expected to fail but did not: check_other"},
		{name: "empty expect file", expect: new(""), wantErr: "failed but not expected: "},
		{name: "no expect file", wantErr: "3 check(s) failed: " + slim + ", " + crashed + ", " + semver + "; to accept them, list them as keys in "},
		{name: "invalid expect file", expect: new("- a\n- b\n"), wantErr: "reading the expect file: parsing "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := start(t, &fakeAPI{statuses: []string{finished(1, 2)}}, tt.expect, nil)

			assert.Contains(t, r.logs, "Failed check: "+semver+"\n    The version attribute must be specified.\n    File: default/app.conf\n")
			assert.Contains(t, r.logs, "Failed check: "+crashed, "a check that ended in an error counts as failed")
			assert.NotContains(t, r.logs, "check_kos_are_accessible", "warnings do not fail a validation")
			require.NotNil(t, r.status, "the outcome is returned with the error")
			assert.Equal(t, 2, r.status.Info.Failure)

			if tt.wantErr == "" {
				require.NoError(t, r.err)
				assert.Contains(t, r.logs, "The 3 failed check(s) are the ones ")
				return
			}
			assert.ErrorContains(t, r.err, tt.wantErr)
		})
	}
}

func TestRun_FailuresWithoutAReportAreAnError(t *testing.T) {
	api := &fakeAPI{statuses: []string{finished(0, 1)}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/app/report/") && r.Header.Get("Content-Type") != "text/html" {
			fmt.Fprint(w, "not json")
			return
		}
		api.handler(t).ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "app.tgz"), []byte("x"), 0o644))

	_, err := Run(t.Context(), New(WithEndpoints(srv.URL+"/login", srv.URL+"/app")), Options{
		AppPath: filepath.Join(dir, "app.tgz"), Username: "user", Password: "pass",
		HTMLReportPath: filepath.Join(dir, "report.html"),
	})
	assert.ErrorContains(t, err, "downloading the JSON report: parsing JSON report")
}

func TestWaitForResult_StopsWhenContextIsCancelled(t *testing.T) {
	api := &fakeAPI{statuses: []string{processing}}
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

func TestClient_AnExpiredTokenIsNotRetried(t *testing.T) {
	api := &fakeAPI{}
	srv := httptest.NewServer(api.handler(t))
	t.Cleanup(srv.Close)
	client := New(WithEndpoints(srv.URL+"/login", srv.URL+"/app"))
	client.token = "expired"
	client.sleep = func(context.Context, time.Duration) error {
		t.Error("an unauthorized call must not be retried")
		return nil
	}

	_, err := client.WaitForResult(t.Context(), "req-1")
	assert.ErrorIs(t, err, ErrUnauthorized)
	assert.EqualError(t, err, "authentication failed: Failed to decrypt the token or your token has expired.")

	_, err = client.HTMLReport(t.Context(), "req-1")
	assert.ErrorIs(t, err, ErrUnauthorized)
}

func TestClient_UnusableReplies(t *testing.T) {
	reply := ""
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, reply) }))
	t.Cleanup(srv.Close)
	client := New(WithEndpoints(srv.URL+"/login", srv.URL+"/app"))
	pkg := filepath.Join(t.TempDir(), "app.tgz")
	require.NoError(t, os.WriteFile(pkg, []byte("x"), 0o644))

	reply = "<html>"
	assert.ErrorContains(t, client.Login(t.Context(), "user", "pass"), "parsing login response")
	_, err := client.Submit(t.Context(), pkg, Tags{})
	assert.ErrorContains(t, err, "parsing validate response")
	_, err = client.WaitForResult(t.Context(), "req-1")
	assert.ErrorContains(t, err, "parsing status response")

	reply = "{}"
	assert.ErrorContains(t, client.Login(t.Context(), "user", "pass"), "login response contained no token")
	_, err = client.Submit(t.Context(), pkg, Tags{})
	assert.ErrorContains(t, err, "validate response contained no request_id")

	_, err = client.Submit(t.Context(), pkg+".missing", Tags{})
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestClient_ServerThatIsDown(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	client := New(WithEndpoints(srv.URL+"/login", srv.URL+"/app"))
	var waits int
	client.sleep = func(context.Context, time.Duration) error { waits++; return nil }

	err := client.Login(t.Context(), "user", "pass")
	assert.ErrorContains(t, err, "giving up after 3 attempts")
	assert.Equal(t, 2, waits, "a connection that fails is tried again")
}

func TestReport_Failures(t *testing.T) {
	assert.Empty(t, (&Report{}).Failures())
}

func TestInfo(t *testing.T) {
	assert.False(t, Info{Warning: 3, ManualCheck: 1, FutureFailure: 2}.HasIssues())
	assert.True(t, Info{Error: 1}.HasIssues())
	assert.True(t, Info{Failure: 1}.HasIssues())
}

func TestSleep(t *testing.T) {
	require.NoError(t, sleep(t.Context(), time.Millisecond))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	assert.ErrorIs(t, sleep(ctx, time.Hour), context.Canceled)
}

func TestReadExpected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "expect.yaml")
	require.NoError(t, os.WriteFile(path, []byte("check_b:\n  comment: known\ncheck_a: ok\n"), 0o644))

	expected, err := ReadExpected(path)
	require.NoError(t, err)
	assert.Equal(t, []string{"check_a", "check_b"}, expected)
}
