package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/cicd-toolkit/spli/pkg/config"
	"github.com/spf13/cobra"
)

// setting is one value `spli configure` stores in a profile.
type setting struct {
	key          string   // name in the config file
	flag         string   // command-line flag
	env          []string // environment variables that answer the prompt
	prompt       string
	help         string // description of the flag
	defaultValue string
	secret       bool
}

var profileSettings = []setting{
	{key: "host", flag: "host", env: []string{"SPLUNK_HOST"}, prompt: "Host", help: "Host name or address of the instance", defaultValue: "localhost"},
	{key: "username", flag: "username", env: []string{"SPLUNK_USERNAME"}, prompt: "Username", help: "Account to sign in with", defaultValue: "admin"},
	{key: "password", flag: "password", env: []string{"SPLUNK_PASSWORD"}, prompt: "Password", help: "Password of the account", defaultValue: "admin", secret: true},
	{key: "admin_port", flag: "adminport", env: []string{"SPLUNK_ADMIN_PORT", "SPLUNK_ADMINPORT"}, prompt: "admin port", help: "Management port of the instance", defaultValue: "8089"},
	{key: "web_port", flag: "webport", env: []string{"SPLUNK_WEB_PORT", "SPLUNK_PORT"}, prompt: "web port", help: "Port of Splunk Web", defaultValue: "8000"},
	{key: "protocol", flag: "webproto", env: []string{"SPLUNK_PROTOCOL", "SPLUNK_PROTO"}, prompt: "protocol", help: "Protocol of Splunk Web, http or https", defaultValue: "http"},
}

func newConfigureCmd() *cobra.Command {
	var profile string
	cmd := &cobra.Command{
		Use:   "configure",
		Short: "Configure the host and account of a Splunk instance",
		Long: `Store the host, ports and account of a Splunk instance in a profile of
~/.spli/config.

Each value is taken from its flag, else from its environment variable
(SPLUNK_HOST, SPLUNK_USERNAME, SPLUNK_PASSWORD, SPLUNK_ADMIN_PORT,
SPLUNK_WEB_PORT, SPLUNK_PROTOCOL), else asked for interactively.

The same variables override the stored profile whenever a command runs.`,
		Example: `  spli configure
  spli configure --profile prod --host splunk.example.com --webproto https`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			if profile == "" {
				profile = cfg.ActiveProfile()
			}

			for _, s := range profileSettings {
				value, err := resolveSetting(cmd, s)
				if err != nil {
					return err
				}
				if err := cfg.Set(profile, s.key, value); err != nil {
					return err
				}
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), "Done")
			return err
		},
	}

	for _, s := range profileSettings {
		cmd.Flags().String(s.flag, "", fmt.Sprintf("%s (default %q)", s.help, s.defaultValue))
	}
	cmd.Flags().StringVarP(&profile, "profile", "p", "", "Profile to store the settings in (default: the active profile)")
	completeFlag(cmd, "profile", completeProfiles)
	completeFlagChoices(cmd, "webproto", "http", "https")
	return cmd
}

// resolveSetting returns a setting's value from its flag, its environment
// variables, or a prompt, in that order.
func resolveSetting(cmd *cobra.Command, s setting) (string, error) {
	if cmd.Flags().Changed(s.flag) {
		return cmd.Flags().GetString(s.flag)
	}
	for _, name := range s.env {
		if value := os.Getenv(name); value != "" {
			return value, nil
		}
	}
	if !s.secret {
		return promptDefault(cmd, s.prompt, s.defaultValue)
	}
	secret, err := promptSecret(cmd, fmt.Sprintf("%s [default %s]", s.prompt, s.defaultValue))
	if err != nil {
		return "", err
	}
	if secret == "" {
		return s.defaultValue, nil
	}
	return secret, nil
}

func newProfileCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "profile [name]",
		Short: "Show or set the active profile",
		Long: `Without an argument, list the profiles and mark the active one with a star.
With the name of a profile, make it the active one: the instance the other
commands talk to. "spli configure --profile <name>" creates a profile.`,
		Example: `  spli profile
  spli profile prod`,
		Args:              cobra.MaximumNArgs(1),
		ValidArgsFunction: completeProfiles,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if len(args) == 0 {
				active := cfg.ActiveProfile()
				for _, name := range cfg.Profiles() {
					marker := " "
					if name == active {
						marker = "*"
					}
					fmt.Fprintln(out, marker, name)
				}
				return nil
			}
			if err := cfg.SetActiveProfile(args[0]); err != nil {
				return fmt.Errorf("%w (configured: %s)", err, strings.Join(cfg.Profiles(), ", "))
			}
			_, err = fmt.Fprintln(out, "Active profile :", args[0])
			return err
		},
	}
}
