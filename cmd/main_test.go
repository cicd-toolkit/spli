package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cicd-toolkit/spli/pkg/splunk/splunktest"
	"github.com/stretchr/testify/require"
)

// isolate gives the test an empty home directory and clears every SPLUNK_*
// variable, so that neither the developer's config nor their environment
// leaks in. It returns the path the config file would have.
func isolate(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	for _, kv := range os.Environ() {
		if name, _, _ := strings.Cut(kv, "="); strings.HasPrefix(name, "SPLUNK_") {
			t.Setenv(name, "")
		}
	}
	return filepath.Join(home, ".spli", "config")
}

// run executes `spli <args>` with stdin as the text typed at prompts, and
// returns what it printed on stdout, without the trailing newline.
func run(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	var stdout bytes.Buffer
	root := NewRootCmd("1.2.3", "abc123")
	root.SetIn(strings.NewReader(stdin))
	root.SetOut(&stdout)
	root.SetErr(new(bytes.Buffer))
	root.SetArgs(args)
	err := root.ExecuteContext(t.Context())
	return strings.TrimRight(stdout.String(), "\n"), err
}

// fakeSplunk starts a fake Splunk and points an isolated environment at it.
func fakeSplunk(t *testing.T, apps ...string) *splunktest.Server {
	t.Helper()
	isolate(t)
	server := splunktest.NewServer(t, apps...)
	opts := server.Options()
	for name, value := range map[string]string{
		"SPLUNK_HOST":       opts.Host,
		"SPLUNK_ADMIN_PORT": opts.AdminPort,
		"SPLUNK_WEB_PORT":   opts.WebPort,
		"SPLUNK_PROTOCOL":   opts.WebProtocol,
		"SPLUNK_USERNAME":   opts.Username,
		"SPLUNK_PASSWORD":   opts.Password,
	} {
		t.Setenv(name, value)
	}
	return server
}

// writeFile creates a file in a temporary directory and returns its path.
func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}
