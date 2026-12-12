package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServerCommands(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"server roles", []string{"server_roles"}, `["indexer", "kv_store"]`},
		{"server info with jsonpath", []string{"serverinfo", "--jsonpath", "entry.0.content.version"}, "9.3.0"},
		{"messages", []string{"messages", "--jsonpath", "entry.#.content.severity"}, `["warn"]`},
		{"messages by its short alias", []string{"msg", "--jsonpath", "entry.#.name"}, `["restart_required"]`},
		{"messages by its original name", []string{"messsage", "--jsonpath", "entry.#.name"}, `["restart_required"]`},
		{"bump", []string{"bump"}, "Bumped version: 2"},
		{"restart", []string{"restart", "--jsonpath", "entry.#"}, "0"},
		{"restart web", []string{"restartui", "--jsonpath", "entry.#"}, "0"},
		{"app list", []string{"app", "list"}, `["search", "splunk_httpinput"]`},
		{"app info", []string{"app", "info", "search", "--jsonpath", "entry.0.content.version"}, "1.0.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeSplunk(t, "search", "splunk_httpinput")

			out, err := run(t, "", tt.args...)
			require.NoError(t, err)
			assert.Equal(t, tt.want, out)
		})
	}
}

func TestRefresh_PrintsTheReport(t *testing.T) {
	fakeSplunk(t)

	out, err := run(t, "", "refresh")
	require.NoError(t, err)
	assert.Contains(t, out, "Refreshing admin/conf-times OK")
}

func TestApp_CreateAndDelete(t *testing.T) {
	server := fakeSplunk(t, "search")

	out, err := run(t, "", "app", "create", "my_app", "--jsonpath", "entry.0.name")
	require.NoError(t, err)
	assert.Equal(t, "my_app", out)

	_, err = run(t, "", "app", "delete", "my_app", "--yes")
	require.NoError(t, err)
	assert.Equal(t, []string{"search"}, server.Apps())
}

func TestApp_DeleteAsksForConfirmation(t *testing.T) {
	server := fakeSplunk(t, "keep_me", "drop_me")

	_, err := run(t, "n\n", "app", "delete", "keep_me")
	require.NoError(t, err)
	_, err = run(t, "y\n", "app", "delete", "drop_me")
	require.NoError(t, err)
	assert.Equal(t, []string{"keep_me"}, server.Apps())

	_, err = run(t, "", "app", "delete", "keep_me")
	assert.ErrorContains(t, err, "Are you sure to delete app", "closed input is not a yes")
	assert.Equal(t, []string{"keep_me"}, server.Apps())
}

func TestApp_Upload(t *testing.T) {
	server := fakeSplunk(t)
	pkg := writeFile(t, "my_app.tgz", "package")

	out, err := run(t, "", "app", "upload", pkg)
	require.NoError(t, err)
	assert.Equal(t, "Uploaded "+pkg, out)
	assert.Equal(t, []string{"my_app"}, server.Apps())

	_, err = run(t, "", "app", "upload", pkg)
	assert.ErrorContains(t, err, "App with this name already exists")

	_, err = run(t, "", "app", "upload", pkg, "--upgrade")
	assert.NoError(t, err)
}

func TestSplunkErrorsAreReported(t *testing.T) {
	fakeSplunk(t)

	_, err := run(t, "", "app", "info", "missing")
	assert.EqualError(t, err, "splunk: 404 Not Found: Could not find object id=missing")

	t.Setenv("SPLUNK_PASSWORD", "wrong")
	_, err = run(t, "", "serverinfo")
	assert.EqualError(t, err, "splunk: 401 Unauthorized: Unauthorized")
}

func TestUnconfiguredInstancePointsToConfigure(t *testing.T) {
	isolate(t)

	_, err := run(t, "", "app", "list")
	assert.ErrorContains(t, err, `profile "default": no Splunk username or password configured`)
	assert.ErrorContains(t, err, "spli configure")
}

func TestArgumentErrors(t *testing.T) {
	isolate(t)

	_, err := run(t, "", "app", "info")
	assert.ErrorContains(t, err, "accepts 1 arg(s), received 0")
	_, err = run(t, "", "serverinfo", "extra")
	assert.ErrorContains(t, err, `unknown command "extra"`)
	_, err = run(t, "", "nope")
	assert.ErrorContains(t, err, `unknown command "nope"`)
}
