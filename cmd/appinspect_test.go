package cmd

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeAppInspect is a stand-in for the AppInspect API that answers with the
// replies the real one gave, shortened. It accepts the account user/pass.
type fakeAppInspect struct {
	failures   int    // failed checks the validation reports
	status     string // validation status, SUCCESS when empty
	submitCode int    // status of the submission, 200 when zero

	calls    []string // "METHOD path" of every request
	account  string   // "username:password" of the login
	package_ string   // "filename:content" of the submitted package
	included string
	excluded string
}

const appInspectReport = `{"request_id":"req-1","reports":[{"groups":[{"checks":[
	{"name":"check_version_is_valid_semver","result":"failure","messages":[{"message":"The version attribute must be specified. File: default/app.conf"}]},
	{"name":"check_that_app_passes_slim_validation_for_cloud","result":"failure","messages":[{"message":"This app failed slim validation."}]},
	{"name":"check_kos_are_accessible","result":"warning","messages":[{"message":"only a warning"}]}
]}]}]}`

// start serves the fake and points an isolated environment at it.
func (f *fakeAppInspect) start(t *testing.T) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /login", func(w http.ResponseWriter, r *http.Request) {
		user, pass, _ := r.BasicAuth()
		f.account = user + ":" + pass
		if f.account != "user:pass" {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"errors":"oauth2: cannot fetch token: 400 Bad Request","msg":"Failed to authenticate user","status":"error","status_code":400}`)
			return
		}
		fmt.Fprint(w, `{"data":{"token":"tok","user":{"username":"user"}},"msg":"Successfully authenticated user and assigned a token","status":"success","status_code":200}`)
	})
	mux.HandleFunc("POST /app/validate", func(w http.ResponseWriter, r *http.Request) {
		if f.submitCode != 0 {
			w.WriteHeader(f.submitCode)
			fmt.Fprint(w, `{"error_code":"invalid_app_package","message":"Unable to process package."}`)
			return
		}
		file, header, err := r.FormFile("app_package")
		require.NoError(t, err)
		content, _ := io.ReadAll(file)
		f.package_ = header.Filename + ":" + string(content)
		f.included, f.excluded = r.FormValue("included_tags"), r.FormValue("excluded_tags")
		fmt.Fprint(w, `{"request_id":"req-1","message":"Validation request submitted.","links":[]}`)
	})
	mux.HandleFunc("GET /app/validate/status/req-1", func(w http.ResponseWriter, _ *http.Request) {
		if f.status != "" {
			fmt.Fprintf(w, `{"request_id":"req-1","links":[],"status":%q}`, f.status)
			return
		}
		fmt.Fprintf(w, `{"request_id":"req-1","links":[{"href":"/v1/app/report/req-1","rel":"report"}],"status":"SUCCESS",`+
			`"info":{"error":0,"failure":%d,"skipped":1,"not_applicable":179,"warning":1,"manual_check":0,"success":72,"future_failure":0}}`, f.failures)
	})
	mux.HandleFunc("GET /app/report/req-1", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") == "text/html" {
			fmt.Fprint(w, "<html>report</html>")
			return
		}
		fmt.Fprint(w, appInspectReport)
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.calls = append(f.calls, r.Method+" "+r.URL.Path)
		if r.URL.Path != "/login" && r.Header.Get("Authorization") != "bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)

	isolate(t)
	t.Setenv("APPINSPECT_LOGIN_URL", srv.URL+"/login")
	t.Setenv("APPINSPECT_URL", srv.URL+"/app")
}

// inspect runs `spli appinspect` on a package in a fresh working directory,
// with the account user/pass in the environment. It returns that directory.
func (f *fakeAppInspect) inspect(t *testing.T, args ...string) (dir, stdout, stderr string, err error) {
	t.Helper()
	f.start(t)
	t.Setenv("SPLUNKBASE_USERNAME", "user")
	t.Setenv("SPLUNKBASE_PASSWORD", "pass")
	dir = t.TempDir()
	t.Chdir(dir)
	require.NoError(t, os.WriteFile("my_app-1.0.0.tgz", []byte("package-bytes"), 0o644))

	stdout, stderr, err = runAll(t, "", append([]string{"appinspect", "--app", "my_app-1.0.0.tgz"}, args...)...)
	return dir, stdout, stderr, err
}

func TestAppInspect_CleanPackage(t *testing.T) {
	fake := &fakeAppInspect{}
	dir, stdout, stderr, err := fake.inspect(t, "--included-tags", "cloud,private_app", "--excluded-tags", "deprecated")
	require.NoError(t, err)

	assert.Equal(t, []string{
		"GET /login",
		"POST /app/validate",
		"GET /app/validate/status/req-1",
		"GET /app/report/req-1",
	}, fake.calls)
	assert.Equal(t, "user:pass", fake.account)
	assert.Equal(t, "my_app-1.0.0.tgz:package-bytes", fake.package_)
	assert.Equal(t, "cloud,private_app", fake.included)
	assert.Equal(t, "deprecated", fake.excluded)

	// The outcome on the standard output, without the API's links.
	assert.JSONEq(t, `{"request_id":"req-1","status":"SUCCESS",
		"info":{"error":0,"failure":0,"skipped":1,"not_applicable":179,"warning":1,"manual_check":0,"success":72,"future_failure":0}}`, stdout)

	// Progress on the standard error.
	assert.Contains(t, stderr, "Logged in to splunk.com as user")
	assert.Contains(t, stderr, "Submitted my_app-1.0.0.tgz for validation, request req-1")
	assert.Contains(t, stderr, "Validation finished: 0 errors, 0 failures, 1 warnings")
	assert.Contains(t, stderr, "HTML report saved to AppInspect_response.html")
	assert.NotContains(t, stderr, "Tags of the checks", "details need --verbose")

	report, err := os.ReadFile(filepath.Join(dir, "AppInspect_response.html"))
	require.NoError(t, err)
	assert.Equal(t, "<html>report</html>", string(report))
}

func TestAppInspect_OutputOptions(t *testing.T) {
	dir, stdout, stderr, err := (&fakeAppInspect{}).inspect(t, "--jsonpath", "info.warning", "--html-report", "report.html", "--verbose")
	require.NoError(t, err)

	assert.Equal(t, "1", stdout)
	assert.FileExists(t, filepath.Join(dir, "report.html"))
	assert.NoFileExists(t, filepath.Join(dir, "AppInspect_response.html"))
	assert.Contains(t, stderr, "Tags of the checks to run: the default; to skip: none")
}

// The report is a by-product: the validation's outcome decides the result.
func TestAppInspect_ReportThatCannotBeSavedIsAWarning(t *testing.T) {
	_, stdout, stderr, err := (&fakeAppInspect{}).inspect(t, "--html-report", "missing-dir/report.html", "--jsonpath", "status")
	require.NoError(t, err)

	assert.Equal(t, "SUCCESS", stdout)
	assert.Contains(t, stderr, "Warning: the HTML report was not saved: ")
}

// The command was called "inspect" up to 2.2.
func TestAppInspect_OldNameStillWorks(t *testing.T) {
	fake := &fakeAppInspect{}
	fake.start(t)
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile("my_app.tgz", []byte("x"), 0o644))

	stdout, err := run(t, "", "inspect", "-a", "my_app.tgz", "-u", "user", "-p", "pass", "--jsonpath", "status")
	require.NoError(t, err)
	assert.Equal(t, "SUCCESS", stdout)
}

func TestAppInspect_ExpectFile(t *testing.T) {
	const (
		semver = "check_version_is_valid_semver"
		slim   = "check_that_app_passes_slim_validation_for_cloud"
	)

	t.Run("failures without an expect file", func(t *testing.T) {
		_, stdout, stderr, err := (&fakeAppInspect{failures: 2}).inspect(t, "--jsonpath", "info.failure")

		assert.EqualError(t, err, "2 check(s) failed: "+slim+", "+semver+"; to accept them, list them as keys in .appinspect_api.expect.yaml")
		assert.Equal(t, "2", stdout, "the outcome is printed even when it fails the command")
		assert.Contains(t, stderr, "Failed check: "+semver+"\n    The version attribute must be specified. File: default/app.conf")
		assert.NotContains(t, stderr, "check_kos_are_accessible")
	})

	t.Run("failures the default expect file allows", func(t *testing.T) {
		fake := &fakeAppInspect{failures: 2}
		fake.start(t)
		t.Chdir(t.TempDir())
		require.NoError(t, os.WriteFile("my_app.tgz", []byte("x"), 0o644))
		require.NoError(t, os.WriteFile(".appinspect_api.expect.yaml", []byte(semver+": no version on purpose\n"+slim+":\n"), 0o644))

		_, stderr, err := runAll(t, "", "appinspect", "--app", "my_app.tgz", "--username", "user", "--password", "pass")
		require.NoError(t, err)
		assert.Contains(t, stderr, "The 2 failed check(s) are the ones .appinspect_api.expect.yaml expects")
	})

	t.Run("failures another expect file does not allow", func(t *testing.T) {
		fake := &fakeAppInspect{failures: 2}
		fake.start(t)
		t.Chdir(t.TempDir())
		require.NoError(t, os.WriteFile("my_app.tgz", []byte("x"), 0o644))
		require.NoError(t, os.WriteFile("expect.yaml", []byte(semver+":\ncheck_other:\n"), 0o644))

		_, err := run(t, "", "appinspect", "--app", "my_app.tgz", "--username", "user", "--password", "pass", "--expect-file", "expect.yaml")
		assert.EqualError(t, err, "the failed checks differ from expect.yaml: failed but not expected: "+slim+"; expected to fail but did not: check_other")
	})
}

func TestAppInspect_Account(t *testing.T) {
	newPackage := func(t *testing.T) {
		t.Helper()
		t.Chdir(t.TempDir())
		require.NoError(t, os.WriteFile("my_app.tgz", []byte("x"), 0o644))
	}

	t.Run("flags beat the environment", func(t *testing.T) {
		fake := &fakeAppInspect{}
		fake.start(t)
		newPackage(t)
		t.Setenv("SPLUNKBASE_USERNAME", "env-user")
		t.Setenv("SPLUNKBASE_PASSWORD", "env-pass")

		_, err := run(t, "", "appinspect", "--app", "my_app.tgz", "--username", "user", "--password", "pass")
		require.NoError(t, err)
		assert.Equal(t, "user:pass", fake.account)
	})

	t.Run("stored by splunkbase setup", func(t *testing.T) {
		fake := &fakeAppInspect{}
		fake.start(t)
		newPackage(t)
		_, err := run(t, "", "splunkbase", "setup", "--username", "user", "--password", "pass")
		require.NoError(t, err)

		_, err = run(t, "", "appinspect", "--app", "my_app.tgz")
		require.NoError(t, err)
		assert.Equal(t, "user:pass", fake.account)
	})

	t.Run("asked for", func(t *testing.T) {
		fake := &fakeAppInspect{}
		fake.start(t)
		newPackage(t)

		_, err := run(t, "user\npass\n", "appinspect", "--app", "my_app.tgz")
		require.NoError(t, err)
		assert.Equal(t, "user:pass", fake.account)
	})

	t.Run("rejected", func(t *testing.T) {
		fake := &fakeAppInspect{}
		fake.start(t)
		newPackage(t)

		stdout, err := run(t, "", "appinspect", "--app", "my_app.tgz", "--username", "user", "--password", "wrong")
		assert.EqualError(t, err, "logging in to splunk.com: authentication failed: Failed to authenticate user\n"+
			"check the account: --username and --password, SPLUNKBASE_USERNAME and SPLUNKBASE_PASSWORD, or `spli splunkbase setup`")
		assert.Equal(t, []string{"GET /login"}, fake.calls, "a rejected account is not tried again")
		assert.Empty(t, stdout)
	})
}

func TestAppInspect_Errors(t *testing.T) {
	t.Run("no package named", func(t *testing.T) {
		fake := &fakeAppInspect{}
		fake.start(t)
		_, err := run(t, "", "appinspect")
		assert.ErrorContains(t, err, `required flag(s) "app" not set`)
		assert.Empty(t, fake.calls)
	})

	t.Run("package that does not exist", func(t *testing.T) {
		fake := &fakeAppInspect{}
		fake.start(t)
		// No account is configured: a mistyped path must not lead to a prompt.
		_, err := run(t, "", "appinspect", "--app", "missing.tgz")
		assert.ErrorIs(t, err, os.ErrNotExist)
		assert.Empty(t, fake.calls)
	})

	t.Run("stray argument", func(t *testing.T) {
		fake := &fakeAppInspect{}
		fake.start(t)
		_, err := run(t, "", "appinspect", "my_app.tgz")
		assert.ErrorContains(t, err, "unknown command")
		assert.Empty(t, fake.calls)
	})

	t.Run("package AppInspect cannot read", func(t *testing.T) {
		fake := &fakeAppInspect{submitCode: http.StatusUnprocessableEntity}
		_, stdout, _, err := fake.inspect(t)
		assert.EqualError(t, err, "submitting the package: status 422: Unable to process package.")
		assert.Equal(t, []string{"GET /login", "POST /app/validate"}, fake.calls, "a refused package is not sent again")
		assert.Empty(t, stdout)
	})

	t.Run("validation that AppInspect could not run", func(t *testing.T) {
		fake := &fakeAppInspect{status: "ERROR"}
		dir, _, _, err := fake.inspect(t)
		assert.EqualError(t, err, "waiting for the validation: AppInspect could not validate the package: status ERROR")
		assert.Len(t, fake.calls, 3, "an ERROR is final: no further status checks")
		assert.NoFileExists(t, filepath.Join(dir, "AppInspect_response.html"))
	})
}
