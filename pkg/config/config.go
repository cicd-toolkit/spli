// Package config reads and writes the spli configuration file, an INI file
// with one section per profile, kept at ~/.spli/config.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/ini.v1"
)

const (
	// DefaultProfile is the profile used when none is active.
	DefaultProfile = "default"

	// Global is the section holding settings shared by all profiles.
	Global = ""

	activeProfileKey = "active_profile"
)

// Config is a loaded configuration file.
type Config struct {
	path string
	file *ini.File
}

// DefaultPath returns the location of the configuration file.
func DefaultPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locating home directory: %w", err)
	}
	return filepath.Join(home, ".spli", "config"), nil
}

// Load reads the configuration file from its default location.
func Load() (*Config, error) {
	path, err := DefaultPath()
	if err != nil {
		return nil, err
	}
	return LoadFile(path)
}

// LoadFile reads the configuration file at path. A missing file is an empty
// configuration; it is created by the first Set.
func LoadFile(path string) (*Config, error) {
	file, err := ini.Load(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		file = ini.Empty()
	case err != nil:
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return &Config{path: path, file: file}, nil
}

// Get returns the value of key in section. A non-empty environment variable
// SPLUNK_<KEY> takes precedence over the file, whatever the section.
func (c *Config) Get(section, key string) string {
	if value := os.Getenv("SPLUNK_" + strings.ToUpper(key)); value != "" {
		return value
	}
	// Look the key up without Section/Key: those create what is missing,
	// which would then be written to the file by the next Set.
	sec, err := c.file.GetSection(section)
	if err != nil {
		return ""
	}
	k, err := sec.GetKey(key)
	if err != nil {
		return ""
	}
	return k.String()
}

// Set stores a value and saves the file.
func (c *Config) Set(section, key, value string) error {
	c.file.Section(section).Key(key).SetValue(value)
	return c.save()
}

// Profiles returns the names of the configured profiles.
func (c *Config) Profiles() []string {
	var names []string
	for _, section := range c.file.Sections() {
		if section.Name() != ini.DefaultSection {
			names = append(names, section.Name())
		}
	}
	return names
}

// ActiveProfile returns the profile commands act on.
func (c *Config) ActiveProfile() string {
	if name := c.Get(Global, activeProfileKey); name != "" {
		return name
	}
	return DefaultProfile
}

// SetActiveProfile makes an existing profile the active one.
func (c *Config) SetActiveProfile(name string) error {
	if !c.file.HasSection(name) || name == ini.DefaultSection {
		return fmt.Errorf("profile %q not found", name)
	}
	return c.Set(Global, activeProfileKey, name)
}

// save writes the file so that only its owner can read it: it holds passwords.
func (c *Config) save() error {
	var buf bytes.Buffer
	if _, err := c.file.WriteTo(&buf); err != nil {
		return fmt.Errorf("encoding config: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(c.path), 0o700); err != nil {
		return fmt.Errorf("creating config directory: %w", err)
	}
	if err := os.WriteFile(c.path, buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}
	// WriteFile keeps the mode of a file that already exists.
	if err := os.Chmod(c.path, 0o600); err != nil {
		return fmt.Errorf("restricting config permissions: %w", err)
	}
	return nil
}
