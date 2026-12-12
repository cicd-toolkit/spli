package splunkbase

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// agreementAPI answers the agreement calls as the live API does; accepted is
// the app's acceptance history.
func agreementAPI(accepted string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v2/agreement/":
			fmt.Fprint(w, `{"agreement":{"id":35,"version_string":"1.2","content":"This Developer Agreement..."}}`)
		case "/api/v2/apps/10889/agreements/":
			fmt.Fprint(w, accepted)
		case "/api/v2/apps/10889/agreements/35/owner_accept/":
			// The live API answers 200 without a body.
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}
}

func TestAcceptAgreement(t *testing.T) {
	client, seen := fakeAPI(t, agreementAPI(`[]`))

	version, accepted, err := client.AcceptAgreement(t.Context(), "10889")
	require.NoError(t, err)
	assert.Equal(t, "1.2", version)
	assert.True(t, accepted)

	require.Len(t, *seen, 3)
	assert.Equal(t, "GET /api/v2/agreement/", (*seen)[0].method+" "+(*seen)[0].path)
	assert.Equal(t, "GET /api/v2/apps/10889/agreements/", (*seen)[1].method+" "+(*seen)[1].path)
	assert.Equal(t, "POST /api/v2/apps/10889/agreements/35/owner_accept/", (*seen)[2].method+" "+(*seen)[2].path)
}

func TestAcceptAgreement_LeavesAnAcceptedVersionAlone(t *testing.T) {
	// The record's id is that of the acceptance, not of the agreement.
	client, seen := fakeAPI(t, agreementAPI(`[{"id":4639,"version_string":"1.2","created_datetime":"2026-12-12T17:52:30.101Z"}]`))

	version, accepted, err := client.AcceptAgreement(t.Context(), "10889")
	require.NoError(t, err)
	assert.Equal(t, "1.2", version)
	assert.False(t, accepted)
	assert.Len(t, *seen, 2)
}

func TestAcceptAgreement_AcceptsANewerVersion(t *testing.T) {
	client, seen := fakeAPI(t, agreementAPI(`[{"id":4000,"version_string":"1.1"}]`))

	_, accepted, err := client.AcceptAgreement(t.Context(), "10889")
	require.NoError(t, err)
	assert.True(t, accepted)
	assert.Len(t, *seen, 3)
}

func TestAcceptAgreement_Failures(t *testing.T) {
	t.Run("no agreement", func(t *testing.T) {
		client, _ := fakeAPI(t, nil) // answers {}
		_, _, err := client.AcceptAgreement(t.Context(), "10889")
		assert.ErrorContains(t, err, "reading the Splunk Developer Agreement: unexpected reply")
	})

	t.Run("app not found", func(t *testing.T) {
		client, seen := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/v2/agreement/" {
				agreementAPI(`[]`)(w, r)
				return
			}
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"detail":"No App matches the given query."}`)
		})
		_, accepted, err := client.AcceptAgreement(t.Context(), "10889")
		assert.ErrorContains(t, err, "reading the agreements app 10889 accepted: splunkbase: 404 Not Found: No App matches the given query.")
		assert.False(t, accepted)
		assert.Len(t, *seen, 2, "nothing is accepted for an app that cannot be read")
	})

	t.Run("not the owner", func(t *testing.T) {
		client, _ := fakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusForbidden)
				fmt.Fprint(w, `{"detail":"You do not have permission to perform this action."}`)
				return
			}
			agreementAPI(`[]`)(w, r)
		})
		_, accepted, err := client.AcceptAgreement(t.Context(), "10889")
		assert.ErrorContains(t, err, "accepting the Splunk Developer Agreement 1.2: splunkbase: 403 Forbidden")
		assert.False(t, accepted)
	})
}
