package splunkbase

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// storageUpload is what the fake package storage received.
type storageUpload struct {
	header http.Header
	fields map[string][]string
	file   string // "filename:content"
	last   string // name of the last form part
}

// fakeStorage stands in for the storage a presigned URL points at. It answers
// with status, as the real one answers 204.
func fakeStorage(t *testing.T, status int) (string, *storageUpload) {
	t.Helper()
	got := &storageUpload{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.header = r.Header.Clone()
		parts, err := r.MultipartReader()
		require.NoError(t, err)
		got.fields = map[string][]string{}
		for {
			part, err := parts.NextPart()
			if err == io.EOF {
				break
			}
			require.NoError(t, err)
			content, _ := io.ReadAll(part)
			got.last = part.FormName()
			if part.FileName() != "" {
				got.file = part.FileName() + ":" + string(content)
				continue
			}
			got.fields[part.FormName()] = append(got.fields[part.FormName()], string(content))
		}
		w.WriteHeader(status)
		fmt.Fprint(w, "<Error><Code>AccessDenied</Code></Error>")
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/bucket", got
}

func writePackage(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "my_app-1.0.0.tgz")
	require.NoError(t, os.WriteFile(path, []byte("package-bytes"), 0o644))
	return path
}

// uploadAPI answers the calls of an upload the way Splunkbase does, with the
// presigned form pointing at storageURL.
func uploadAPI(storageURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case loginPath:
			http.SetCookie(w, &http.Cookie{Name: "sessionid", Value: "sess", Path: "/"})
			fmt.Fprint(w, `<feed><id>tok-123</id></feed>`)
		case "/api/v2/presigned_url/":
			fmt.Fprintf(w, `{"url":%q,"fields":{"key":"media/uploaded/abc.tgz","AWSAccessKeyId":"key-id","policy":"p","signature":"s"}}`, storageURL)
		case "/api/v2/apps/10886/upload/":
			fmt.Fprint(w, `{"id":70544}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}
}

func TestUploadPackage(t *testing.T) {
	storageURL, stored := fakeStorage(t, http.StatusNoContent)
	client, seen := fakeAPI(t, uploadAPI(storageURL))
	require.NoError(t, client.Login(t.Context(), "user", "pass"))

	packageID, err := client.UploadPackage(t.Context(), "10886", writePackage(t))
	require.NoError(t, err)
	assert.Equal(t, "70544", packageID)

	require.Len(t, *seen, 3)
	presign, register := (*seen)[1], (*seen)[2]
	assert.Equal(t, "POST /api/v2/presigned_url/", presign.method+" "+presign.path)
	assert.JSONEq(t, `{"filename":"my_app-1.0.0.tgz"}`, presign.body)
	assert.Equal(t, "POST /api/v2/apps/10886/upload/", register.method+" "+register.path)
	assert.Equal(t, map[string][]string{
		"filename": {"my_app-1.0.0.tgz"},
		"s3_key":   {"media/uploaded/abc.tgz"},
	}, register.form)

	assert.Equal(t, map[string][]string{
		"key":            {"media/uploaded/abc.tgz"},
		"AWSAccessKeyId": {"key-id"},
		"policy":         {"p"},
		"signature":      {"s"},
	}, stored.fields)
	assert.Equal(t, "my_app-1.0.0.tgz:package-bytes", stored.file)
	assert.Equal(t, "file", stored.last, "the storage ignores fields that follow the file")
	assert.Empty(t, stored.header.Get("X-Auth-Token"), "the session must not reach the storage host")
	assert.Empty(t, stored.header.Get("Cookie"))
}

func TestUploadPackage_Failures(t *testing.T) {
	t.Run("storage refuses the package", func(t *testing.T) {
		storageURL, _ := fakeStorage(t, http.StatusForbidden)
		client, seen := fakeAPI(t, uploadAPI(storageURL))

		_, err := client.UploadPackage(t.Context(), "10886", writePackage(t))
		assert.ErrorContains(t, err, "uploading the package: 403 Forbidden: <Error><Code>AccessDenied</Code></Error>")
		assert.Len(t, *seen, 1, "a package that was not stored must not be registered")
	})

	t.Run("draft already has a release", func(t *testing.T) {
		storageURL, _ := fakeStorage(t, http.StatusNoContent)
		client, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/v2/apps/10886/upload/" {
				w.WriteHeader(http.StatusConflict)
				fmt.Fprint(w, `{"errors":"Only one release is allowed for a draft app."}`)
				return
			}
			uploadAPI(storageURL)(w, r)
		})

		_, err := client.UploadPackage(t.Context(), "10886", writePackage(t))
		assert.ErrorContains(t, err, "registering the uploaded package: splunkbase: 409 Conflict: Only one release is allowed for a draft app.")
	})

	t.Run("no upload form", func(t *testing.T) {
		client, _ := fakeAPI(t, nil) // answers {}
		_, err := client.UploadPackage(t.Context(), "10886", writePackage(t))
		assert.ErrorContains(t, err, "requesting an upload URL: unexpected reply")
	})

	t.Run("missing package", func(t *testing.T) {
		storageURL, _ := fakeStorage(t, http.StatusNoContent)
		client, _ := fakeAPI(t, uploadAPI(storageURL))
		_, err := client.UploadPackage(t.Context(), "10886", filepath.Join(t.TempDir(), "missing.tgz"))
		assert.ErrorIs(t, err, os.ErrNotExist)
	})
}

// validationAPI answers one reply per poll, repeating the last.
func validationAPI(t *testing.T, replies ...string) (*Client, *int) {
	t.Helper()
	polls, pauses := 0, 0
	client, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v2/apps/validation/70544/", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, replies[min(polls, len(replies)-1)])
		polls++
	})
	client.sleep = func(context.Context, time.Duration) error { pauses++; return nil }
	return client, &pauses
}

func TestWaitForValidation(t *testing.T) {
	// The two finished replies are the ones the live API gave.
	const (
		pending = `{"result":"Pending","details":{}}`
		pass    = `{"result":"Pass","details":{}}`
		fail    = `{"result":"Fail","details":{"failures":["The \"check_for_updates\" field found in app.conf must not be disabled"]}}`
	)

	t.Run("pass", func(t *testing.T) {
		client, pauses := validationAPI(t, pending, pending, pass)
		validation, err := client.WaitForValidation(t.Context(), "70544")
		require.NoError(t, err)
		assert.True(t, validation.Passed())
		assert.JSONEq(t, pass, string(validation.Raw))
		assert.Equal(t, 2, *pauses)
	})

	t.Run("fail", func(t *testing.T) {
		client, pauses := validationAPI(t, fail)
		validation, err := client.WaitForValidation(t.Context(), "70544")
		require.NoError(t, err)
		assert.True(t, validation.Done())
		assert.False(t, validation.Passed())
		assert.Equal(t, []string{`The "check_for_updates" field found in app.conf must not be disabled`}, validation.Failures)
		assert.Zero(t, *pauses)
	})

	t.Run("never finishes", func(t *testing.T) {
		client, pauses := validationAPI(t, pending)
		_, err := client.WaitForValidation(t.Context(), "70544")
		assert.ErrorContains(t, err, "still being validated after 40 checks")
		assert.Equal(t, 39, *pauses)
	})

	t.Run("cancelled", func(t *testing.T) {
		client, _ := validationAPI(t, pending)
		ctx, cancel := context.WithCancel(t.Context())
		client.sleep = func(ctx context.Context, _ time.Duration) error { cancel(); return ctx.Err() }
		_, err := client.WaitForValidation(ctx, "70544")
		assert.ErrorIs(t, err, context.Canceled)
	})

	t.Run("API error", func(t *testing.T) {
		client, _ := fakeAPI(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"detail":"Not found."}`)
		})
		_, err := client.WaitForValidation(t.Context(), "70544")
		assert.ErrorContains(t, err, "404 Not Found: Not found.")
	})
}

func TestSleepContext(t *testing.T) {
	require.NoError(t, sleepContext(t.Context(), time.Millisecond))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	assert.ErrorIs(t, sleepContext(ctx, time.Hour), context.Canceled)
}
