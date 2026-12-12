package cmd

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/cicd-toolkit/spli/pkg/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// profileValues reads back what a profile of the config file holds.
func profileValues(t *testing.T, path, profile string, keys ...string) map[string]string {
	t.Helper()
	cfg, err := config.LoadFile(path)
	require.NoError(t, err)
	values := map[string]string{}
	for _, key := range keys {
		values[key] = cfg.Get(profile, key)
	}
	return values
}

func TestConfigure_FromFlags(t *testing.T) {
	path := isolate(t)

	out, err := run(t, "", "configure", "--profile", "prod",
		"--host", "splunk.example.com", "--username", "alice", "--password", "s3cret",
		"--adminport", "9089", "--webport", "9000", "--webproto", "https")
	require.NoError(t, err)
	assert.Equal(t, "Done", out)

	assert.Equal(t, map[string]string{
		"host": "splunk.example.com", "username": "alice", "password": "s3cret",
		"admin_port": "9089", "web_port": "9000", "protocol": "https",
	}, profileValues(t, path, "prod", "host", "username", "password", "admin_port", "web_port", "protocol"))
}

func TestConfigure_PromptsWithDefaults(t *testing.T) {
	path := isolate(t)

	// Answers, in order: host, username, password, admin port, web port, protocol.
	_, err := run(t, "splunk.example.com\n\nhunter2\n\n\nhttps\n", "configure")
	require.NoError(t, err)

	assert.Equal(t, map[string]string{
		"host": "splunk.example.com", "username": "admin", "password": "hunter2",
		"admin_port": "8089", "web_port": "8000", "protocol": "https",
	}, profileValues(t, path, config.DefaultProfile, "host", "username", "password", "admin_port", "web_port", "protocol"))
}

func TestConfigure_FlagsBeatEnvironmentBeatsPrompts(t *testing.T) {
	path := isolate(t)
	t.Setenv("SPLUNK_HOST", "from-env")
	t.Setenv("SPLUNK_USERNAME", "env-user")
	t.Setenv("SPLUNK_ADMINPORT", "7089") // the variable name `configure` has always read
	t.Setenv("SPLUNK_WEB_PORT", "7000")

	_, err := run(t, "typed-password\n\n", "configure", "--host", "from-flag")
	require.NoError(t, err)

	cfg, err := config.LoadFile(path)
	require.NoError(t, err)
	// Read the file's own values: the environment would otherwise shadow them.
	for _, name := range []string{"SPLUNK_HOST", "SPLUNK_USERNAME", "SPLUNK_ADMINPORT", "SPLUNK_WEB_PORT"} {
		t.Setenv(name, "")
	}
	assert.Equal(t, "from-flag", cfg.Get(config.DefaultProfile, "host"))
	assert.Equal(t, "env-user", cfg.Get(config.DefaultProfile, "username"))
	assert.Equal(t, "typed-password", cfg.Get(config.DefaultProfile, "password"))
	assert.Equal(t, "7089", cfg.Get(config.DefaultProfile, "admin_port"))
	assert.Equal(t, "7000", cfg.Get(config.DefaultProfile, "web_port"))
	assert.Equal(t, "http", cfg.Get(config.DefaultProfile, "protocol"))
}

func TestConfigure_ClosedInputIsAnError(t *testing.T) {
	path := isolate(t)

	_, err := run(t, "", "configure")
	assert.ErrorContains(t, err, "Host")
	assert.NoFileExists(t, path)
}

func TestProfile(t *testing.T) {
	isolate(t)
	for _, profile := range []string{"default", "prod"} {
		_, err := run(t, "", "configure", "--profile", profile, "--host", "h", "--username", "u",
			"--password", "p", "--adminport", "1", "--webport", "2", "--webproto", "http")
		require.NoError(t, err)
	}

	out, err := run(t, "", "profile")
	require.NoError(t, err)
	assert.Equal(t, "* default\n  prod", out)

	out, err = run(t, "", "profile", "prod")
	require.NoError(t, err)
	assert.Equal(t, "Active profile : prod", out)

	out, err = run(t, "", "profile")
	require.NoError(t, err)
	assert.Equal(t, "  default\n* prod", out)

	_, err = run(t, "", "profile", "staging")
	assert.EqualError(t, err, `profile "staging" not found (configured: default, prod)`)
}

func TestSplunkbaseSetup_StoresTheAccountWhereItIsRead(t *testing.T) {
	path := isolate(t)

	out, err := run(t, "alice\nhunter2\n", "splunkbase", "setup")
	require.NoError(t, err)
	assert.Equal(t, "Stored the Splunkbase account of alice", out)

	assert.Equal(t, map[string]string{"splunkbase_username": "alice", "splunkbase_password": "hunter2"},
		profileValues(t, path, splunkbaseProfile, "splunkbase_username", "splunkbase_password"))

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestVersion(t *testing.T) {
	out, err := run(t, "", "version")
	require.NoError(t, err)
	assert.Equal(t, "1.2.3 (Git SHA abc123)", out)

	out, err = run(t, "", "--version")
	require.NoError(t, err)
	assert.Equal(t, "spli version 1.2.3 (Git SHA abc123)", out)
}

func TestRootWithoutCommand(t *testing.T) {
	out, err := run(t, "")
	require.NoError(t, err)
	help, err := run(t, "", "--help")
	require.NoError(t, err)

	assert.Equal(t, help, out, "spli on its own prints its help")
	assert.Contains(t, out, "Available Commands:")
	assert.Contains(t, out, "splunkbase")
}

func TestLatestRelease(t *testing.T) {
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/latest" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"name":"1.3.0","tag_name":"1.3.0"}`))
	}))
	t.Cleanup(github.Close)

	name, err := latestRelease(t.Context(), github.URL+"/latest")
	require.NoError(t, err)
	assert.Equal(t, "1.3.0", name)

	_, err = latestRelease(t.Context(), github.URL+"/missing")
	assert.ErrorContains(t, err, "404")
}

func TestDocs_GeneratesAPagePerCommand(t *testing.T) {
	dir := t.TempDir()

	_, err := run(t, "", "docs", "--path", dir)
	require.NoError(t, err)
	for _, page := range []string{"spli.md", "spli_app_upload.md", "spli_messages.md", "spli_splunkbase_release_download.md"} {
		assert.FileExists(t, filepath.Join(dir, page))
	}

	_, err = run(t, "", "docs", "--path", filepath.Join(dir, "missing"))
	assert.ErrorContains(t, err, "is not an existing directory")
}
