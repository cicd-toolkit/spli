package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadFile_MissingFileIsEmptyAndNotCreated(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".spli", "config")

	cfg, err := LoadFile(path)
	require.NoError(t, err)

	assert.Empty(t, cfg.Get(DefaultProfile, "host"))
	assert.Empty(t, cfg.Profiles())
	assert.Equal(t, DefaultProfile, cfg.ActiveProfile())
	assert.NoFileExists(t, path)
}

func TestSet_CreatesAPrivateFileThatLoadsBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".spli", "config")
	cfg, err := LoadFile(path)
	require.NoError(t, err)

	require.NoError(t, cfg.Set("prod", "host", "splunk.example.com"))
	require.NoError(t, cfg.Set("prod", "password", "s3cret"))

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	reloaded, err := LoadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "splunk.example.com", reloaded.Get("prod", "host"))
	assert.Equal(t, []string{"prod"}, reloaded.Profiles())
}

func TestSet_TightensAnExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	require.NoError(t, os.WriteFile(path, []byte("[default]\nhost = old\n"), 0o644))
	cfg, err := LoadFile(path)
	require.NoError(t, err)

	require.NoError(t, cfg.Set(DefaultProfile, "host", "new"))

	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestLoadFile_MalformedFileIsReportedAndLeftAlone(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	require.NoError(t, os.WriteFile(path, []byte("[default\nhost = x\n"), 0o600))

	_, err := LoadFile(path)
	assert.ErrorContains(t, err, path)

	content, readErr := os.ReadFile(path)
	require.NoError(t, readErr)
	assert.Equal(t, "[default\nhost = x\n", string(content))
}

func TestGet_EnvironmentOverridesTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	require.NoError(t, os.WriteFile(path, []byte("[default]\nhost = from-file\nadmin_port = 8089\n"), 0o600))
	cfg, err := LoadFile(path)
	require.NoError(t, err)

	t.Setenv("SPLUNK_HOST", "from-env")
	t.Setenv("SPLUNK_ADMIN_PORT", "") // empty means unset

	assert.Equal(t, "from-env", cfg.Get(DefaultProfile, "host"))
	assert.Equal(t, "8089", cfg.Get(DefaultProfile, "admin_port"))
}

func TestActiveProfile(t *testing.T) {
	t.Setenv("SPLUNK_ACTIVE_PROFILE", "")
	cfg, err := LoadFile(filepath.Join(t.TempDir(), "config"))
	require.NoError(t, err)
	require.NoError(t, cfg.Set("prod", "host", "splunk.example.com"))

	assert.EqualError(t, cfg.SetActiveProfile("staging"), `profile "staging" not found`)
	assert.Equal(t, DefaultProfile, cfg.ActiveProfile())

	require.NoError(t, cfg.SetActiveProfile("prod"))
	assert.Equal(t, "prod", cfg.ActiveProfile())
	assert.Equal(t, []string{"prod"}, cfg.Profiles(), "the global section is not a profile")

	t.Setenv("SPLUNK_ACTIVE_PROFILE", "from-env")
	assert.Equal(t, "from-env", cfg.ActiveProfile())
}
