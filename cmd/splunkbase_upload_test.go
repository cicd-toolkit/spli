package cmd

import (
	"cmp"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sbPublishing is a fake Splunkbase for the commands that publish: it answers
// the agreement and upload calls with the replies the live API gave.
type sbPublishing struct {
	accepted   string // agreements app 10886 has accepted, none when empty
	acceptCode int    // status of accepting the agreement, 200 when zero
	uploadCode int    // status of registering the package, 200 when zero
	validation string // reply to the validation poll

	stored string // the package the storage received
}

const (
	sbAgreementAccepted = `[{"id":4639,"version_string":"1.2","content":"This Developer Agreement...","created_datetime":"2026-12-12T17:52:30.101Z"}]`
	sbValidationPass    = `{"result":"Pass","details":{}}`
	sbValidationFail    = `{"result":"Fail","details":{"failures":["The \"check_for_updates\" field found in app.conf must not be disabled"]}}`
)

func (f *sbPublishing) handler(t *testing.T) http.HandlerFunc {
	t.Helper()
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		f.stored = string(body)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(storage.Close)

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v2/agreement/":
			fmt.Fprint(w, `{"agreement":{"id":35,"version_string":"1.2","content":"This Developer Agreement..."}}`)
		case "/api/v2/apps/10886/agreements/":
			fmt.Fprint(w, cmp.Or(f.accepted, "[]"))
		case "/api/v2/apps/10886/agreements/35/owner_accept/":
			if f.acceptCode != 0 {
				w.WriteHeader(f.acceptCode)
				fmt.Fprint(w, `{"detail":"You do not have permission to perform this action."}`)
			}
		case "/api/v2/presigned_url/":
			fmt.Fprintf(w, `{"url":%q,"fields":{"key":"media/uploaded/abc.tgz","policy":"p"}}`, storage.URL)
		case "/api/v2/apps/10886/upload/":
			if f.uploadCode != 0 {
				w.WriteHeader(f.uploadCode)
				fmt.Fprint(w, `{"errors":"Only one release is allowed for a draft app."}`)
				return
			}
			fmt.Fprint(w, `{"id":70545}`)
		case "/api/v2/apps/validation/70545/":
			fmt.Fprint(w, f.validation)
		case "/api/v2/apps/10886/submit/":
			fmt.Fprint(w, `{}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}
}

// run executes `spli splunkbase <args>` against the fake with an account set.
func (f *sbPublishing) run(t *testing.T, args ...string) (stdout, stderr string, calls []string, err error) {
	t.Helper()
	seen := fakeSplunkbase(t, f.handler(t))
	for key, value := range sbAccount {
		t.Setenv("SPLUNKBASE_"+key, value)
	}
	stdout, stderr, err = runAll(t, "", append([]string{"splunkbase"}, args...)...)
	for _, req := range *seen {
		calls = append(calls, req.method+" "+req.uri)
	}
	return stdout, stderr, calls, err
}

var (
	sbLoginCall  = "POST /api/account:login/"
	sbAcceptance = []string{
		"GET /api/v2/agreement/",
		"GET /api/v2/apps/10886/agreements/",
		"POST /api/v2/apps/10886/agreements/35/owner_accept/",
	}
	sbUploadCalls = []string{
		"POST /api/v2/presigned_url/",
		"POST /api/v2/apps/10886/upload/",
		"GET /api/v2/apps/validation/70545/",
	}
)

func sbCalls(groups ...[]string) []string {
	calls := []string{sbLoginCall}
	for _, group := range groups {
		calls = append(calls, group...)
	}
	return calls
}

func TestSplunkbaseUpload(t *testing.T) {
	pkg := writeFile(t, "my_app-1.0.1.tgz", "package-bytes")
	fake := &sbPublishing{validation: sbValidationPass}

	out, stderr, calls, err := fake.run(t, "upload", "10886", pkg, "--jsonpath", "@this")
	require.NoError(t, err)

	assert.Equal(t, sbValidationPass, out)
	assert.Equal(t, sbCalls(sbAcceptance, sbUploadCalls), calls)
	assert.Contains(t, stderr, "Accepted the Splunk Developer Agreement 1.2 for app 10886")
	assert.Contains(t, stderr, "Uploaded package 70545")
	assert.Contains(t, fake.stored, `filename="my_app-1.0.1.tgz"`)
	assert.Contains(t, fake.stored, "package-bytes")
}

func TestSplunkbaseUpload_Agreement(t *testing.T) {
	pkg := writeFile(t, "my_app-1.0.1.tgz", "package-bytes")

	t.Run("already accepted", func(t *testing.T) {
		fake := &sbPublishing{validation: sbValidationPass, accepted: sbAgreementAccepted}
		_, stderr, calls, err := fake.run(t, "upload", "10886", pkg)
		require.NoError(t, err)
		assert.Equal(t, sbCalls(sbAcceptance[:2], sbUploadCalls), calls, "an accepted agreement must not be accepted again")
		assert.NotContains(t, stderr, "Accepted")
	})

	t.Run("opted out", func(t *testing.T) {
		fake := &sbPublishing{validation: sbValidationPass}
		_, stderr, calls, err := fake.run(t, "upload", "10886", pkg, "--accept-agreement=false")
		require.NoError(t, err)
		assert.Equal(t, sbCalls(sbUploadCalls), calls)
		assert.NotContains(t, stderr, "Accepted")
	})

	t.Run("refused", func(t *testing.T) {
		fake := &sbPublishing{validation: sbValidationPass, acceptCode: http.StatusForbidden}
		_, _, calls, err := fake.run(t, "upload", "10886", pkg)
		assert.EqualError(t, err, "accepting the Splunk Developer Agreement 1.2: splunkbase: 403 Forbidden: You do not have permission to perform this action.\n"+
			"use --accept-agreement=false to skip this step")
		assert.Equal(t, sbCalls(sbAcceptance), calls, "nothing is uploaded when the agreement could not be accepted")
	})
}

func TestSplunkbaseUpload_RejectedPackageFails(t *testing.T) {
	pkg := writeFile(t, "my_app-1.0.1.tgz", "package-bytes")
	fake := &sbPublishing{validation: sbValidationFail}

	out, _, _, err := fake.run(t, "upload", "10886", pkg, "--jsonpath", "@this")

	assert.EqualError(t, err, `the package failed validation: The "check_for_updates" field found in app.conf must not be disabled`)
	assert.Equal(t, sbValidationFail, out, "the result is printed even when the package is rejected")
}

func TestSplunkbaseUpload_NoWait(t *testing.T) {
	pkg := writeFile(t, "my_app-1.0.1.tgz", "package-bytes")
	fake := &sbPublishing{}

	out, _, calls, err := fake.run(t, "upload", "10886", pkg, "--no-wait", "--jsonpath", "id")
	require.NoError(t, err)

	assert.Equal(t, "70545", out)
	assert.Equal(t, sbCalls(sbAcceptance, sbUploadCalls[:2]), calls, "the validation must not be polled")
}

func TestSplunkbaseUpload_Errors(t *testing.T) {
	_, _, calls, err := (&sbPublishing{}).run(t, "upload", "10886", "missing.tgz")
	assert.ErrorContains(t, err, "missing.tgz")
	assert.Empty(t, calls, "a missing package is reported before anything is sent")

	// A draft app holds a single release; this is the live API's answer to a second.
	pkg := writeFile(t, "my_app-1.0.1.tgz", "package-bytes")
	_, _, _, err = (&sbPublishing{uploadCode: http.StatusConflict}).run(t, "upload", "10886", pkg)
	assert.EqualError(t, err, "registering the uploaded package: splunkbase: 409 Conflict: Only one release is allowed for a draft app.")

	_, _, _, err = (&sbPublishing{}).run(t, "upload", "10886")
	assert.ErrorContains(t, err, "accepts 2 arg(s), received 1")
}

func TestSplunkbaseSubmit_AcceptsTheAgreementFirst(t *testing.T) {
	submit := []string{"POST /api/v2/apps/10886/submit/"}

	_, stderr, calls, err := (&sbPublishing{}).run(t, "app", "submit", "10886")
	require.NoError(t, err)
	assert.Equal(t, sbCalls(sbAcceptance, submit), calls)
	assert.Contains(t, stderr, "Accepted the Splunk Developer Agreement 1.2 for app 10886")

	_, _, calls, err = (&sbPublishing{accepted: sbAgreementAccepted}).run(t, "app", "submit", "10886")
	require.NoError(t, err)
	assert.Equal(t, sbCalls(sbAcceptance[:2], submit), calls)

	_, _, calls, err = (&sbPublishing{}).run(t, "app", "submit", "10886", "--accept-agreement=false")
	require.NoError(t, err)
	assert.Equal(t, sbCalls(submit), calls)

	_, _, calls, err = (&sbPublishing{acceptCode: http.StatusForbidden}).run(t, "app", "submit", "10886")
	assert.ErrorContains(t, err, "use --accept-agreement=false to skip this step")
	assert.Equal(t, sbCalls(sbAcceptance), calls, "an app whose agreement could not be accepted is not submitted")
}
