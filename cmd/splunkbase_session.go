package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/cicd-toolkit/spli/pkg/config"
	"github.com/cicd-toolkit/spli/pkg/splunkbase"
	"github.com/spf13/cobra"
)

// A Splunkbase login takes about a second and opens a session that lasts
// hours, so the session is kept between commands, next to the config file and
// as private as it: ~/.spli/splunkbase-session.json. Keeping it is a
// convenience: every failure to read or write it just means a login.

// sbStoredSession is a session together with whose it is.
type sbStoredSession struct {
	URL      string `json:"url"`
	Username string `json:"username"`
	splunkbase.Session
}

func sbSessionPath() (string, error) {
	configPath, err := config.DefaultPath()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(configPath), "splunkbase-session.json"), nil
}

// sbLoadSession returns the stored session of an account on a Splunkbase
// host, if there is one that can still be used.
func sbLoadSession(baseURL, username string) (splunkbase.Session, bool) {
	path, err := sbSessionPath()
	if err != nil {
		return splunkbase.Session{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return splunkbase.Session{}, false
	}
	var stored sbStoredSession
	if err := json.Unmarshal(data, &stored); err != nil {
		return splunkbase.Session{}, false
	}
	if stored.URL != baseURL || stored.Username != username || !stored.Valid(time.Now()) {
		return splunkbase.Session{}, false
	}
	return stored.Session, true
}

// sbSaveSession stores a session for the next commands.
func sbSaveSession(baseURL, username string, session splunkbase.Session) {
	path, err := sbSessionPath()
	if err != nil {
		return
	}
	data, err := json.Marshal(sbStoredSession{URL: baseURL, Username: username, Session: session})
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return
	}
	// Written aside and moved into place, so that a command running at the
	// same time never reads half a file. Only its owner may read it.
	temp, err := os.CreateTemp(filepath.Dir(path), ".splunkbase-session-*")
	if err != nil {
		return
	}
	defer func() { _ = os.Remove(temp.Name()) }() // nothing to remove once the file is moved
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return
	}
	if err := temp.Close(); err != nil {
		return
	}
	_ = os.Rename(temp.Name(), path) // CreateTemp made it with mode 0600
}

// sbForgetSession removes the stored session and reports whether there was one.
func sbForgetSession() (bool, error) {
	path, err := sbSessionPath()
	if err != nil {
		return false, err
	}
	err = os.Remove(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	return err == nil, err
}

func newSplunkbaseLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Forget the stored Splunkbase session",
		Long: `Remove the Splunkbase session that spli keeps between commands, in ~/.spli/splunkbase-session.json, so that the next command logs in again.

The session itself stays open on Splunkbase until it expires, about twelve hours after the login: the API offers no way to end it. The account stored by "spli splunkbase setup" is not touched.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			found, err := sbForgetSession()
			if err != nil {
				return err
			}
			message := "There was no stored Splunkbase session"
			if found {
				message = "Forgot the stored Splunkbase session"
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), message)
			return err
		},
	}
}
