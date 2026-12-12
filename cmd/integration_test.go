package cmd

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The integration tests run against a real Splunk instance, the one of the
// active profile in ~/.spli/config. They are skipped unless SPLUNK_VERSION
// names the version of that instance, as the CI matrix does:
//
//	docker run -d -p 8000:8000 -p 8089:8089 -e SPLUNK_START_ARGS=--accept-license \
//	    -e SPLUNK_PASSWORD=Admin-1234 splunk/splunk:9.3.0 start
//	spli configure
//	SPLUNK_VERSION=9.3.0 go test ./cmd -run Integration

// splunkVersion returns the version under test, skipping the test without one.
func splunkVersion(t *testing.T) string {
	t.Helper()
	version := os.Getenv("SPLUNK_VERSION")
	if version == "" {
		t.Skip("SPLUNK_VERSION is not set: no Splunk instance to test against")
	}
	return version
}

// appPackage builds a minimal installable app package and returns its path.
func appPackage(t *testing.T, name, version string) string {
	t.Helper()
	conf := fmt.Sprintf("[launcher]\nversion = %s\n\n[ui]\nis_visible = 0\nlabel = %s\n\n[package]\nid = %s\n", version, name, name)

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	require.NoError(t, tw.WriteHeader(&tar.Header{Name: name + "/default/app.conf", Mode: 0o644, Size: int64(len(conf))}))
	_, err := tw.Write([]byte(conf))
	require.NoError(t, err)
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())

	path := filepath.Join(t.TempDir(), name+".tgz")
	require.NoError(t, os.WriteFile(path, buf.Bytes(), 0o644))
	return path
}

func TestIntegration_ServerInfo(t *testing.T) {
	version := splunkVersion(t)

	out, err := run(t, "", "serverinfo", "--jsonpath", "entry.0.content.version")
	require.NoError(t, err)
	assert.Equal(t, version, out)
}

// Splunk adds the kv_store role once its KV store is up, which can be well
// after splunkd starts answering: the instance has the role or not depending
// on when it is asked. The test therefore checks the roles a standalone
// instance always has, and accepts kv_store on top of them.
func TestIntegration_ServerRoles(t *testing.T) {
	major, _, _ := strings.Cut(splunkVersion(t), ".")
	want := []string{"indexer", "license_master"}
	if n, err := strconv.Atoi(major); err == nil && n >= 9 {
		want = append(want, "license_manager")
	}

	out, err := run(t, "", "server_roles")
	require.NoError(t, err)
	var roles []string
	require.NoError(t, json.Unmarshal([]byte(out), &roles), "server_roles printed %q", out)

	roles = slices.DeleteFunc(roles, func(role string) bool { return role == "kv_store" })
	assert.ElementsMatch(t, want, roles)
}

func TestIntegration_AppLifecycle(t *testing.T) {
	splunkVersion(t)
	const app = "spli_it_created"
	_, _ = run(t, "", "app", "delete", app, "--yes") // left over from an interrupted run

	out, err := run(t, "", "app", "create", app, "--jsonpath", "entry.0.name")
	require.NoError(t, err)
	assert.Equal(t, app, out)

	out, err = run(t, "", "app", "list")
	require.NoError(t, err)
	assert.Contains(t, out, `"`+app+`"`)
	assert.Contains(t, out, `"search"`)

	out, err = run(t, "", "app", "info", app, "--jsonpath", "entry.0.name")
	require.NoError(t, err)
	assert.Equal(t, app, out)

	_, err = run(t, "", "app", "delete", app, "--yes")
	require.NoError(t, err)
	_, err = run(t, "", "app", "info", app)
	assert.ErrorContains(t, err, "404")
}

func TestIntegration_AppUpload(t *testing.T) {
	splunkVersion(t)
	const app = "spli_it_uploaded"
	_, _ = run(t, "", "app", "delete", app, "--yes") // left over from an interrupted run
	t.Cleanup(func() { _, _ = run(t, "", "app", "delete", app, "--yes") })

	_, err := run(t, "", "app", "upload", appPackage(t, app, "1.0.0"))
	require.NoError(t, err)
	out, err := run(t, "", "app", "info", app, "--jsonpath", "entry.0.content.version")
	require.NoError(t, err)
	assert.Equal(t, "1.0.0", out)

	newer := appPackage(t, app, "2.0.0")
	_, err = run(t, "", "app", "upload", newer)
	assert.ErrorContains(t, err, "already exists")

	_, err = run(t, "", "app", "upload", newer, "--upgrade")
	require.NoError(t, err)
	out, err = run(t, "", "app", "info", app, "--jsonpath", "entry.0.content.version")
	require.NoError(t, err)
	assert.Equal(t, "2.0.0", out)

	_, err = run(t, "", "app", "upload", writeFile(t, "spli_it_broken.tgz", "not an archive"))
	assert.ErrorContains(t, err, "splunk rejected spli_it_broken.tgz")
}

func TestIntegration_WebCommands(t *testing.T) {
	splunkVersion(t)

	out, err := run(t, "", "messages", "--jsonpath", "entry.#")
	require.NoError(t, err)
	_, err = strconv.Atoi(out)
	assert.NoError(t, err, "messages should report an entry count, got %q", out)

	first, err := run(t, "", "bump")
	require.NoError(t, err)
	second, err := run(t, "", "bump")
	require.NoError(t, err)
	before, err := strconv.Atoi(strings.TrimPrefix(first, "Bumped version: "))
	require.NoError(t, err)
	assert.Equal(t, fmt.Sprintf("Bumped version: %d", before+1), second)

	out, err = run(t, "", "refresh")
	require.NoError(t, err)
	assert.Contains(t, out, "Entity refresh control page")
}
