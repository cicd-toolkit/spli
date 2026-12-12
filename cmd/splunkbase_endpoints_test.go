package cmd

import (
	"cmp"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cicd-toolkit/spli/pkg/splunkbase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sbEndpointTest calls one endpoint through its command and states the
// request the API must receive.
type sbEndpointTest struct {
	args []string // the command line after "spli splunkbase <group> <name>"; "file:<name>" becomes the path of a file

	reply     string // what the API answers; empty for a reply without a body
	replyType string // Content-Type of the reply, JSON when empty

	method, uri string
	json        string              // the JSON body, if the endpoint takes one
	form        map[string][]string // the multipart text fields, if it takes a form
	files       map[string]string   // the multipart files, as "filename:content"
}

// sbEndpointTests has one entry per endpoint of the catalogue, keyed by the
// endpoint's group and name.
//
// The replies marked "live" are what the real API answered in December 2026 to
// that very call, shortened and with the account's details replaced, on test
// apps made for the purpose. Every endpoint was called and all but "release
// report-analysis" answered with a success; that one's request alone is pinned.
var sbEndpointTests = map[string]sbEndpointTest{
	// Apps
	"app list": { // live
		args:   []string{"--query", "aws", "--categories", "security,it_ops", "--cloud-compatible", "true", "--limit", "1"},
		reply:  `{"offset":0,"limit":1,"total":15,"results":[{"id":10022,"app_id":"os_aws_search","app_name":"Search for AWS"}]}`,
		method: "GET", uri: "/api/v2/apps/?categories=security%2Cit_ops&cloud_compatible=true&limit=1&query=aws",
	},
	"app create": { // live
		args:   []string{"--draft", "--name", "spli upload test", "--categories", "29,6"},
		reply:  `{"id":10886,"name":"spli upload test","support":"not_supported","access":"unrestricted","archive_status":"live","product":"splunk"}`,
		method: "POST", uri: "/api/v2/apps/",
		form: map[string][]string{"draft": {"true"}, "name": {"spli upload test"}, "categories": {"29", "6"}},
	},
	"app get": { // live
		args:   []string{"10886"},
		reply:  `{"id":10886,"app_id":"spli_upload_test","app_name":"spli upload test","access":"unrestricted","archive_status":"live"}`,
		method: "GET", uri: "/api/v2/apps/10886/",
	},
	"app replace": { // live; without a license it answers 400 {"license_name":["License name is required."]}
		args: []string{"10891", "--name", "spli api test", "--license-name", "Apache License Version 2.0",
			"--license-url", "https://www.apache.org/licenses/LICENSE-2.0.html", "--app-type", "addon", "--categories", "9", "--display-editors=false"},
		reply:  `{"id":10891,"name":"spli api test","license_name":"Apache License Version 2.0","license_url":"https://www.apache.org/licenses/LICENSE-2.0.html","app_type":"addon","categories":[9],"display_editors":false}`,
		method: "PUT", uri: "/api/v2/apps/10891/",
		json: `{"name":"spli api test","license_name":"Apache License Version 2.0","license_url":"https://www.apache.org/licenses/LICENSE-2.0.html","app_type":"addon","categories":[9],"display_editors":false}`,
	},
	"app update": { // live
		args:   []string{"10886", "--short-description", "Empty app used to test uploads made with spli."},
		reply:  `{"id":10886,"name":"spli upload test","short_description":"Empty app used to test uploads made with spli.","latest_release":null}`,
		method: "PATCH", uri: "/api/v2/apps/10886/",
		json: `{"short_description":"Empty app used to test uploads made with spli."}`,
	},
	"app delete": { // live
		args:   []string{"10886"},
		method: "DELETE", uri: "/api/v2/apps/10886/",
	},
	"app approval": { // live
		args:   []string{"10886"},
		reply:  `{"approval_status":"None","rejection_reasons":[]}`,
		method: "GET", uri: "/api/v2/apps/10886/approval/",
	},
	"app archive": { // live; on a draft it archived the app too, but answered 500 "A server error occurred."
		args:   []string{"10891", "--archive-reason", "Test of the archive endpoint."},
		reply:  `{"id":10891,"archive_status":"archived_manually"}`,
		method: "POST", uri: "/api/v2/apps/10891/archive/",
		json: `{"archive_reason":"Test of the archive endpoint."}`,
	},
	"app inquire": { // live; an app whose access is unrestricted answers 404
		args:   []string{"10891"},
		reply:  `{"inquiry_url":"https://example.com/access"}`,
		method: "GET", uri: "/api/v2/apps/10891/inquire/",
	},
	"app owner set": { // live: it opens an owner transfer, see "owner-transfer list"
		args:   []string{"10891", "--created-by", "someone@example.com"},
		reply:  `{"created_by":"someone@example.com"}`,
		method: "POST", uri: "/api/v2/apps/10891/owner_update/",
		json: `{"created_by":"someone@example.com"}`,
	},
	"app owner update": { // live
		args:   []string{"10891", "--created-by", "someone@example.com"},
		reply:  `{"created_by":"someone@example.com"}`,
		method: "PATCH", uri: "/api/v2/apps/10891/owner_update/",
		json: `{"created_by":"someone@example.com"}`,
	},
	"app ownership get": { // live
		args:   []string{"10886"},
		reply:  `{"pm_owner":null,"em_owner":null,"bom_url":"","partner":null,"attribution_type":"Individual","updated_at":"2026-12-12T17:38:41.389258Z"}`,
		method: "GET", uri: "/api/v2/apps/10886/ownership/",
	},
	"app ownership replace": { // live
		args:   []string{"10891", "--attribution-type", "Individual", "--bom-url", "https://example.com/bom2"},
		reply:  `{"pm_owner":null,"em_owner":null,"bom_url":"https://example.com/bom2","partner":null,"attribution_type":"Individual","updated_at":"2026-12-12T17:57:42.602289Z"}`,
		method: "PUT", uri: "/api/v2/apps/10891/ownership/",
		json: `{"attribution_type":"Individual","bom_url":"https://example.com/bom2"}`,
	},
	"app ownership update": { // live
		args:   []string{"10891", "--bom-url", "https://example.com/bom"},
		reply:  `{"pm_owner":null,"em_owner":null,"bom_url":"https://example.com/bom","partner":null,"attribution_type":"Individual","updated_at":"2026-12-12T17:57:42.602289Z"}`,
		method: "PATCH", uri: "/api/v2/apps/10891/ownership/",
		json: `{"bom_url":"https://example.com/bom"}`,
	},
	"app rating get": { // live
		args:   []string{"10886"},
		reply:  `{"user_rating":null}`,
		method: "GET", uri: "/api/v2/apps/10886/rating/",
	},
	"app rating set": { // live
		args:   []string{"10891", "--user-rating", "5"},
		reply:  `{"rating":{"count":1,"average":5}}`,
		method: "POST", uri: "/api/v2/apps/10891/rating/",
		json: `{"user_rating":5}`,
	},
	"app reinstate": { // live; a draft and an app that is not archived answer 400, see TestSplunkbase_ErrorsOfTheLiveAPI
		args:   []string{"10891"},
		method: "POST", uri: "/api/v2/apps/10891/reinstate/",
	},
	"app reinstate-update": { // live
		args:   []string{"10891"},
		method: "PATCH", uri: "/api/v2/apps/10891/reinstate/",
	},
	"app submit": { // live; a draft with missing fields answers 400, see TestSplunkbase_ErrorsOfTheLiveAPI.
		// On its own here: by default it accepts the Developer Agreement first, see the agreement tests.
		args:   []string{"10891", "--accept-agreement=false"},
		reply:  `{}`,
		method: "POST", uri: "/api/v2/apps/10891/submit/",
	},
	"app upload": { // live
		args:   []string{"10886", "--filename", "spli_upload_test-1.0.0.tgz", "--s3-key", "media/uploaded/abc.tgz"},
		reply:  `{"id":70543}`,
		method: "POST", uri: "/api/v2/apps/10886/upload/",
		form: map[string][]string{"filename": {"spli_upload_test-1.0.0.tgz"}, "s3_key": {"media/uploaded/abc.tgz"}},
	},
	"package validation": { // live
		args:   []string{"70543"},
		reply:  `{"result":"Fail","details":{"failures":["The \"check_for_updates\" field found in app.conf must not be disabled"]}}`,
		method: "GET", uri: "/api/v2/apps/validation/70543/",
	},
	"presigned-url": { // live
		args:   []string{"--filename", "spli_upload_test-1.0.0.tgz"},
		reply:  `{"url":"https://storage.example/bucket","fields":{"key":"media/uploaded/abc.tgz","AWSAccessKeyId":"id","x-amz-security-token":"t","policy":"p","signature":"s"}}`,
		method: "POST", uri: "/api/v2/presigned_url/",
		json: `{"filename":"spli_upload_test-1.0.0.tgz"}`,
	},

	// Packages and releases
	"package list": { // live
		args: []string{"10886", "--limit", "2", "--page", "1"},
		reply: `[{"app_id":10886,"status":"pass","is_uploaded":true,"security_validation_passed":true,"package_validation_passed":true,"release_id":126415,"errors":[]},` +
			`{"app_id":10886,"status":"fail","is_uploaded":true,"security_validation_passed":true,"package_validation_passed":false,"release_id":null,"errors":["The \"check_for_updates\" field found in app.conf must not be disabled"]}]`,
		method: "GET", uri: "/api/v2/apps/10886/packages/?limit=2&page=1",
	},
	"package get": { // live
		args:   []string{"10886", "70544"},
		reply:  `{"app_id":10886,"status":"pass","is_uploaded":true,"security_validation_passed":true,"package_validation_passed":true,"release_id":126415,"errors":[]}`,
		method: "GET", uri: "/api/v2/apps/10886/packages/70544/",
	},
	"package in-progress": { // live
		args:   []string{"10886"},
		reply:  `{"in_progress":false}`,
		method: "GET", uri: "/api/v2/apps/10886/packages/in_progress/",
	},
	"release list": { // live
		args:   []string{"10886", "--limit", "5"},
		reply:  `{"total":1,"results":[{"release_id":126415,"release_name":"1.0.0","notes":"","size":814,"filename":"spli-upload-test_100.tgz","passed_validation":true}]}`,
		method: "GET", uri: "/api/v2/apps/10886/releases/?limit=5",
	},
	"release replace": { // live
		args:   []string{"10886", "126415", "--release-notes", "Test upload.", "--public=false", "--product-versions", "10.4,10.5"},
		reply:  `{"id":126415,"app":10886,"name":"1.0.0","release_notes":"Test upload.","public":false,"CIM_versions":[],"product_versions":[]}`,
		method: "PUT", uri: "/api/v2/apps/10886/releases/126415/",
		json: `{"release_notes":"Test upload.","public":false,"product_versions":["10.4","10.5"]}`,
	},
	"release update": { // live
		args:   []string{"10886", "126415", "--release-notes", "First test upload.", "--cim-versions", "5.x,6.x"},
		reply:  `{"id":126415,"app":10886,"name":"1.0.0","release_notes":"First test upload.","public":false,"CIM_versions":[],"product_versions":[]}`,
		method: "PATCH", uri: "/api/v2/apps/10886/releases/126415/",
		json: `{"release_notes":"First test upload.","CIM_versions":["5.x","6.x"]}`,
	},
	"release delete": { // live
		args:   []string{"10886", "126415"},
		method: "DELETE", uri: "/api/v2/apps/10886/releases/126415/",
	},
	"release custom-issues": { // live
		args:   []string{"10886", "126415"},
		reply:  `{"items":[]}`,
		method: "GET", uri: "/api/v2/apps/10886/releases/126415/custom_issues/",
	},
	"release download": { // live: redirects to the package; see the test below
		args:   []string{"10886", "1.0.0", "--lead", "false"},
		method: "GET", uri: "/api/v2/apps/10886/releases/1.0.0/download/?lead=false",
	},
	"release generated-metadata": { // live
		args:   []string{"10886", "126415"},
		reply:  `{"completed_at":"2026-12-12T17:39:39.608843Z","status":"COMPLETED","result":{"summary":"A minimal add-on.","short_description":"","details":"","installation":"","troubleshooting":""}}`,
		method: "GET", uri: "/api/v2/apps/10886/releases/126415/generated_metadata/",
	},
	"release report-analysis": { // live: answered 404, see TestSplunkbase_ErrorsOfTheLiveAPI
		args:   []string{"10886", "126415"},
		method: "GET", uri: "/api/v2/apps/10886/releases/126415/report_analysis/",
	},
	"release validation-report-html": { // live
		args:  []string{"10886", "126415", "--download", "true"},
		reply: "<!DOCTYPE html>\n<html lang=\"en\"><head><meta charset=\"utf-8\" /></head></html>", replyType: "text/html",
		method: "GET", uri: "/api/v2/apps/10886/releases/126415/validation_report_html/?download=true",
	},
	"release validation-report": { // live
		args:   []string{"10886", "126415"},
		reply:  `{"report":{"app_author":"spli","app_name":"spli upload test","app_package_id":"spli_upload_test","app_version":"1.0.0","run_parameters":{"included_tags":["cloud"]},"groups":[]}}`,
		method: "GET", uri: "/api/v2/apps/10886/releases/126415/validation_report/",
	},
	"release validation-status": { // live, with the release's ID and with its name
		args:   []string{"10886", "1.0.0"},
		reply:  `{"status":"success"}`,
		method: "GET", uri: "/api/v2/apps/10886/releases/1.0.0/validation_status/",
	},

	// Listing metadata
	"icon upload": { // live
		args:   []string{"10886", "--file", "file:icon.png"},
		reply:  `{"url":"https://cdn.splunkbase.splunk.com/media/public/icons/3f7eb888-f653-11f1-9bbc-06490573705d.png"}`,
		method: "POST", uri: "/api/v2/apps/10886/icon/",
		form: map[string][]string{}, files: map[string]string{"file": "icon.png:content of icon.png"},
	},
	"icon delete": { // live
		args:   []string{"10886"},
		method: "DELETE", uri: "/api/v2/apps/10886/icon/",
	},
	"app leads": { // live
		args:   []string{"10886", "--start", "2026-12-01", "--end", "2026-12-12", "--include-all"},
		reply:  `{"items":[]}`,
		method: "GET", uri: "/api/v2/apps/10886/leads/?end=2026-12-12&include_all=true&start=2026-12-01",
	},
	"app required-fields": { // live
		args: []string{"10886"},
		reply: `{"required_fields":["app_type","categories","description","draft_package","license_name","license_url","name","version_compatibility"],` +
			`"missing_fields":["app_type","categories","description","license_name","license_url","version_compatibility"]}`,
		method: "GET", uri: "/api/v2/apps/10886/required_fields/",
	},
	"screenshot list": { // live
		args:   []string{"10886"},
		reply:  `[{"id":19685,"url":"https://cdn.splunkbase.splunk.com/media/public/screenshots/bdc16ba6-4e87-4d2b-b7da-ab0aa2c86baa.webp"}]`,
		method: "GET", uri: "/api/v2/apps/10886/screenshots/",
	},
	"screenshot upload": { // live
		args:   []string{"10886", "--file", "file:shot.png"},
		reply:  `{"id":19685,"url":"https://cdn.splunkbase.splunk.com/media/public/screenshots/bdc16ba6-4e87-4d2b-b7da-ab0aa2c86baa.webp"}`,
		method: "POST", uri: "/api/v2/apps/10886/screenshots/",
		form: map[string][]string{}, files: map[string]string{"file": "shot.png:content of shot.png"},
	},
	"screenshot get": { // live
		args:   []string{"10886", "19685"},
		reply:  `{"id":19685,"url":"https://cdn.splunkbase.splunk.com/media/public/screenshots/bdc16ba6-4e87-4d2b-b7da-ab0aa2c86baa.webp"}`,
		method: "GET", uri: "/api/v2/apps/10886/screenshots/19685/",
	},
	"screenshot replace": { // live
		args:   []string{"10886", "19685", "--order", "1"},
		reply:  `{"id":19685,"url":"https://cdn.splunkbase.splunk.com/media/public/screenshots/bdc16ba6-4e87-4d2b-b7da-ab0aa2c86baa.webp"}`,
		method: "PUT", uri: "/api/v2/apps/10886/screenshots/19685/",
		form: map[string][]string{"order": {"1"}},
	},
	"screenshot update": { // live
		args:   []string{"10886", "19685", "--order", "2"},
		reply:  `{"id":19685,"url":"https://cdn.splunkbase.splunk.com/media/public/screenshots/bdc16ba6-4e87-4d2b-b7da-ab0aa2c86baa.webp"}`,
		method: "PATCH", uri: "/api/v2/apps/10886/screenshots/19685/",
		form: map[string][]string{"order": {"2"}},
	},
	"screenshot delete": { // live
		args:   []string{"10886", "19685"},
		method: "DELETE", uri: "/api/v2/apps/10886/screenshots/19685/",
	},
	"app stats": { // live
		args:   []string{"10886", "--category", "dl_app_version", "--chart-type", "bar", "--start-date", "2026-12-01", "--end-date", "2026-12-03"},
		reply:  `[["date", "20261201", "20261202"]]`,
		method: "GET", uri: "/api/v2/apps/10886/stats/?category=dl_app_version&chart_type=bar&end_date=2026-12-03&start_date=2026-12-01",
	},
	"app namecheck": { // live: no body when the name is free, 400 {"name":["That app name is already taken"]} otherwise
		args:   []string{"--name", "spli upload test"},
		method: "GET", uri: "/api/v2/apps/namecheck/?name=spli+upload+test",
	},

	// Reference data
	"categories": { // live
		reply:  `[{"id":29,"name":"ai","display_name":"Artificial Intelligence"},{"id":6,"name":"business_analytics","display_name":"Business Analytics"}]`,
		method: "GET", uri: "/api/v2/categories/",
	},
	"cim-versions": { // live
		reply:  `[{"id":52,"version_string":"8.x"},{"id":19,"version_string":"6.x"}]`,
		method: "GET", uri: "/api/v2/cim_versions/",
	},
	"filters": { // live
		reply:  `[{"key":"built_by","label":"Built By","options":[{"key":"splunk","label":"Splunk"},{"key":"cisco","label":"Cisco"}]}]`,
		method: "GET", uri: "/api/v2/filters/",
	},
	"licenses": { // live
		reply:  `{"oss_licenses":{"apache2":{"id":0,"name":"Apache License Version 2.0","url":"https://www.apache.org/licenses/LICENSE-2.0.html"}}}`,
		method: "GET", uri: "/api/v2/licenses/",
	},
	"product-versions": { // live
		args:   []string{"--product", "splunk", "--version-string", "10.8"},
		reply:  `[{"id":138,"version_string":"10.8","status":"live","release_datetime":null}]`,
		method: "GET", uri: "/api/v2/product_versions/?product=splunk&version_string=10.8",
	},

	// Agreements
	"agreement get": { // live
		reply:  `{"agreement":{"id":35,"version_string":"1.2","content":"This Developer Agreement (\"Agreement\") governs..."}}`,
		method: "GET", uri: "/api/v2/agreement/",
	},
	"agreement list": { // live, after the agreement was accepted; [] before
		args:   []string{"10889"},
		reply:  `[{"id":4639,"version_string":"1.2","content":"This Developer Agreement (\"Agreement\") governs...","created_datetime":"2026-12-12T17:52:30.101Z"}]`,
		method: "GET", uri: "/api/v2/apps/10889/agreements/",
	},
	"agreement accept": { // live
		args:   []string{"10891", "35"},
		method: "POST", uri: "/api/v2/apps/10891/agreements/35/accept/",
	},
	"agreement owner-accept": { // live
		args:   []string{"10889", "35"},
		method: "POST", uri: "/api/v2/apps/10889/agreements/35/owner_accept/",
	},

	// Access
	"invitation list": { // live
		args:   []string{"--app-id", "10891", "--role", "EDITOR", "--search", "alice"},
		reply:  `{"total":1,"results":[{"id":275402,"invoker":{"username":"someone@example.com","display_name":"Some One"},"target":{"username":"alice","display_name":"alice"},"app":10891,"app_name":"spli api test","app_is_draft":true,"role":"EDITOR","event":"create","event_id":1,"created_datetime":"2026-12-12T17:58:00.218431Z"}]}`,
		method: "GET", uri: "/api/v2/invitations/?app_id=10891&role=EDITOR&search=alice",
	},
	"invitation create": { // live: the invitation is in "invitation list" afterwards
		args:   []string{"--app", "10891", "--role", "EDITOR", "--target", "alice"},
		reply:  `{}`,
		method: "POST", uri: "/api/v2/invitations/",
		json: `{"app":10891,"role":"EDITOR","target":"alice"}`,
	},
	"invitation replace": { // live
		args:   []string{"275405", "--event", "revoke"},
		reply:  `{"id":275404,"invoker":"someone@example.com","target":"alice","app":10891,"app_name":"spli api test","app_is_draft":true,"role":"DOWNLOADER","event":"revoke","event_id":2,"created_datetime":"2026-12-12T17:58:24.437177Z"}`,
		method: "PUT", uri: "/api/v2/invitations/275405/",
		json: `{"event":"revoke"}`,
	},
	"invitation update": { // live: the reply is a new record, with its own id
		args:   []string{"275402", "--event", "revoke"},
		reply:  `{"id":275404,"invoker":"someone@example.com","target":"alice","app":10891,"app_name":"spli api test","app_is_draft":true,"role":"EDITOR","event":"revoke","event_id":2,"created_datetime":"2026-12-12T17:58:24.437177Z"}`,
		method: "PATCH", uri: "/api/v2/invitations/275402/",
		json: `{"event":"revoke"}`,
	},
	"owner-transfer list": { // live
		args:   []string{"--limit", "10", "--page", "1"},
		reply:  `{"total":1,"results":[{"id":"62434f67-46bd-4654-bc84-f255bdc40a74","target":{"username":"someone@example.com","display_name":"Some One"},"event":"create","app":{"id":10891,"name":"spli api test","draft":true},"invoker":{"username":"someone@example.com","display_name":"Some One"},"created_datetime":"2026-12-12T17:58:22.085330Z"}]}`,
		method: "GET", uri: "/api/v2/owner_transfers/?limit=10&page=1",
	},
	"owner-transfer replace": { // live
		args:   []string{"62434f67-46bd-4654-bc84-f255bdc40a74", "--event", "accept"},
		reply:  `{"id":"62434f67-46bd-4654-bc84-f255bdc40a74","target":{"username":"someone@example.com","display_name":"Some One"},"event":"accept","app":{"id":10891,"name":"spli api test","draft":true},"invoker":{"username":"someone@example.com","display_name":"Some One"},"created_datetime":"2026-12-12T17:58:22.085330Z"}`,
		method: "PUT", uri: "/api/v2/owner_transfers/62434f67-46bd-4654-bc84-f255bdc40a74/",
		json: `{"event":"accept"}`,
	},
	"owner-transfer update": { // live
		args:   []string{"62434f67-46bd-4654-bc84-f255bdc40a74", "--event", "cancel"},
		reply:  `{"id":"62434f67-46bd-4654-bc84-f255bdc40a74","target":{"username":"someone@example.com","display_name":"Some One"},"event":"cancel","app":{"id":10891,"name":"spli api test","draft":true},"invoker":{"username":"someone@example.com","display_name":"Some One"},"created_datetime":"2026-12-12T17:58:22.085330Z"}`,
		method: "PATCH", uri: "/api/v2/owner_transfers/62434f67-46bd-4654-bc84-f255bdc40a74/",
		json: `{"event":"cancel"}`,
	},
	"whoami": { // live, with the account's details replaced
		reply:  `{"id":1,"username":"someone","apps":[],"apps_editable":[],"apps_drafts":[],"api_tos_accepted":false,"partner":null,"is_admin":false,"features":[{"id":70,"name":"app-analyzer"}]}`,
		method: "GET", uri: "/api/v2/whoami/",
	},
}

func TestSplunkbase_EveryEndpoint(t *testing.T) {
	endpoints := splunkbase.Endpoints()
	assert.Len(t, sbEndpointTests, len(endpoints), "tests for endpoints that are not in the catalogue")

	for _, ep := range endpoints {
		command := append(strings.Fields(ep.Group), ep.Name)
		name := strings.Join(command, " ")
		t.Run(name, func(t *testing.T) {
			tt, ok := sbEndpointTests[name]
			require.True(t, ok, "endpoint %s %s has no test", ep.Method, ep.Path)

			args := command
			for _, arg := range tt.args {
				if file, ok := strings.CutPrefix(arg, "file:"); ok {
					arg = writeFile(t, file, "content of "+file)
				}
				args = append(args, arg)
			}
			if name == "release download" {
				testSBDownload(t, tt, args)
				return
			}

			out, seen, err := runSB(t, func(w http.ResponseWriter, _ *http.Request) {
				if tt.reply == "" {
					w.WriteHeader(http.StatusNoContent)
					return
				}
				w.Header().Set("Content-Type", cmp.Or(tt.replyType, "application/json"))
				fmt.Fprint(w, tt.reply)
			}, sbAccount, args...)
			require.NoError(t, err)

			// Endpoints that need an account log in first; public ones do not.
			if ep.Auth {
				require.Len(t, seen, 2)
				assert.Equal(t, "POST /api/account:login/", seen[0].method+" "+seen[0].uri)
				assert.Equal(t, "tok-123", seen[1].token)
			} else {
				require.Len(t, seen, 1)
				assert.Empty(t, seen[0].token)
			}
			call := seen[len(seen)-1]

			assert.Equal(t, tt.method, call.method)
			assert.Equal(t, tt.uri, call.uri)
			assert.Equal(t, ep.Method+" /api/v2"+ep.Path, tt.method+" "+pathPattern(tt.uri, ep), "the test and the catalogue disagree")

			switch {
			case tt.json != "":
				assert.Equal(t, "application/json", call.contentType)
				assert.JSONEq(t, tt.json, call.body)
			case tt.form != nil:
				fields, files := call.multipartForm(t)
				assert.Equal(t, tt.form, fields)
				if tt.files == nil {
					tt.files = map[string]string{}
				}
				assert.Equal(t, tt.files, files)
			default:
				assert.Empty(t, call.body)
				assert.Empty(t, call.contentType)
			}

			switch {
			case tt.reply == "":
				assert.Empty(t, out)
			case tt.replyType == "":
				assert.JSONEq(t, tt.reply, out)
			default:
				assert.Equal(t, tt.reply, out)
			}
		})
	}
}

// testSBDownload runs the download endpoint, which answers with a redirect to
// the package instead of a document.
func testSBDownload(t *testing.T, tt sbEndpointTest, args []string) {
	t.Helper()
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "package-bytes")
	}))
	t.Cleanup(cdn.Close)
	dest := filepath.Join(t.TempDir(), "pkg.tgz")

	out, seen, err := runSB(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, cdn.URL+"/spli-upload-test_100.tgz", http.StatusFound)
	}, sbAccount, append(args, "--output", dest)...)
	require.NoError(t, err)

	require.Len(t, seen, 2)
	assert.Equal(t, tt.method, seen[1].method)
	assert.Equal(t, tt.uri, seen[1].uri)
	assert.Equal(t, dest, out)
	content, err := os.ReadFile(dest)
	require.NoError(t, err)
	assert.Equal(t, "package-bytes", string(content))
}

// pathPattern turns the path of uri back into the endpoint's pattern, putting
// each path parameter's name where its value is.
func pathPattern(uri string, ep splunkbase.Endpoint) string {
	path, _, _ := strings.Cut(uri, "?")
	got := strings.Split(path, "/")
	want := strings.Split("/api/v2"+ep.Path, "/")
	if len(got) != len(want) {
		return path
	}
	for i, segment := range want {
		if strings.HasPrefix(segment, "{") && got[i] != "" {
			got[i] = segment
		}
	}
	return strings.Join(got, "/")
}
