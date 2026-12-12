package splunk_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cicd-toolkit/spli/pkg/splunk"
	"github.com/cicd-toolkit/spli/pkg/splunk/splunktest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func newClient(t *testing.T, apps ...string) (*splunk.Client, *splunktest.Server) {
	t.Helper()
	server := splunktest.NewServer(t, apps...)
	client, err := splunk.New(server.Options())
	require.NoError(t, err)
	return client, server
}

// pkg writes a fake app package and returns its path.
func pkg(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

func TestNew_RequiresAnAccount(t *testing.T) {
	_, err := splunk.New(splunk.Options{Host: "splunk.example.com"})
	assert.ErrorContains(t, err, "no Splunk username or password")
}

func TestREST_ServerInfo(t *testing.T) {
	client, _ := newClient(t)

	info, err := client.ServerInfo(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "9.3.0", gjson.GetBytes(info, "entry.0.content.version").String())
}

func TestREST_AppLifecycle(t *testing.T) {
	client, server := newClient(t, "search")

	_, err := client.CreateApp(t.Context(), "my_app")
	require.NoError(t, err)
	apps, err := client.Apps(t.Context())
	require.NoError(t, err)
	assert.JSONEq(t, `["my_app","search"]`, gjson.GetBytes(apps, "entry.#.name").Raw)

	app, err := client.App(t.Context(), "my_app")
	require.NoError(t, err)
	assert.Equal(t, "my_app", gjson.GetBytes(app, "entry.0.name").String())

	_, err = client.DeleteApp(t.Context(), "my_app")
	require.NoError(t, err)
	assert.Equal(t, []string{"search"}, server.Apps())
}

func TestREST_ErrorsCarrySplunksMessage(t *testing.T) {
	client, _ := newClient(t)

	_, err := client.App(t.Context(), "missing")

	var splunkErr *splunk.Error
	require.ErrorAs(t, err, &splunkErr)
	assert.Equal(t, 404, splunkErr.StatusCode)
	assert.EqualError(t, err, "splunk: 404 Not Found: Could not find object id=missing")
}

func TestREST_WrongPassword(t *testing.T) {
	server := splunktest.NewServer(t)
	opts := server.Options()
	opts.Password = "wrong"
	client, err := splunk.New(opts)
	require.NoError(t, err)

	_, err = client.Apps(t.Context())
	assert.EqualError(t, err, "splunk: 401 Unauthorized: Unauthorized")

	_, err = client.Bump(t.Context())
	assert.EqualError(t, err, "splunk web login: splunk: 401 Unauthorized: Login failed")
}

func TestRestartControls(t *testing.T) {
	client, server := newClient(t)

	_, err := client.Restart(t.Context())
	require.NoError(t, err)
	_, err = client.RestartWebUI(t.Context())
	require.NoError(t, err)

	assert.Equal(t, []string{
		"POST /services/server/control/restart",
		"POST /services/server/control/restart_webui",
	}, server.Requests())
}

func TestWeb_LogsInOnceForSeveralCalls(t *testing.T) {
	client, server := newClient(t)

	first, err := client.Bump(t.Context())
	require.NoError(t, err)
	second, err := client.Bump(t.Context())
	require.NoError(t, err)
	messages, err := client.Messages(t.Context())
	require.NoError(t, err)

	assert.Equal(t, "2", first)
	assert.Equal(t, "3", second)
	assert.Equal(t, "warn", gjson.GetBytes(messages, "entry.0.content.severity").String())
	assert.Equal(t, []string{
		"GET /en-GB/account/login",
		"POST /en-GB/account/login",
		"GET /en-GB/_bump",
		"POST /en-GB/_bump",
		"GET /en-GB/_bump",
		"POST /en-GB/_bump",
		"GET /en-GB/splunkd/__raw/services/messages",
	}, server.Requests())
}

func TestWeb_Refresh(t *testing.T) {
	client, _ := newClient(t)

	report, err := client.Refresh(t.Context())
	require.NoError(t, err)
	assert.Contains(t, report, "Refreshing admin/conf-times OK")
}

func TestWeb_UploadApp(t *testing.T) {
	client, server := newClient(t, "search")
	app := pkg(t, "my_app.tgz", "package")

	require.NoError(t, client.UploadApp(t.Context(), app, false))
	assert.Equal(t, []string{"my_app", "search"}, server.Apps())

	err := client.UploadApp(t.Context(), app, false)
	assert.EqualError(t, err, "splunk rejected my_app.tgz: App with this name already exists. Select upgrade app to overwrite the existing app.")

	assert.NoError(t, client.UploadApp(t.Context(), app, true), "upgrade overwrites an installed app")
}

func TestWeb_UploadApp_Failures(t *testing.T) {
	client, server := newClient(t)

	err := client.UploadApp(t.Context(), pkg(t, "broken.tgz", "corrupt"), false)
	assert.ErrorContains(t, err, "splunk rejected broken.tgz: There was an error processing the upload")

	err = client.UploadApp(t.Context(), filepath.Join(t.TempDir(), "missing.tgz"), false)
	assert.ErrorIs(t, err, os.ErrNotExist)

	assert.Empty(t, server.Apps())
}
