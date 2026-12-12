// Package cmd holds the spli commands. Each file builds the commands of one
// area; NewRootCmd assembles them.
package cmd

import (
	"fmt"
	"os"
	"regexp"

	"github.com/cicd-toolkit/spli/pkg/config"
	"github.com/cicd-toolkit/spli/pkg/splunk"
	"github.com/spf13/cobra"
	"github.com/tidwall/gjson"
)

var semverPattern = regexp.MustCompile(`\d+\.\d+\.\d+`)

// NewRootCmd builds the spli command tree. version is the build's version
// string and commit the git revision it was built from.
func NewRootCmd(version, commit string) *cobra.Command {
	root := &cobra.Command{
		Use:   "spli",
		Short: "Command-line tool for Splunk, Splunkbase and AppInspect",
		Long: `spli manages a Splunk instance, publishes apps on Splunkbase and validates
them with AppInspect.

"spli configure" stores the instance and its account. Commands that print JSON
take --jsonpath, a gjson path (https://github.com/tidwall/gjson) selecting what
to print.`,
		Example: `  spli configure
  spli app list
  spli serverinfo --jsonpath entry.0.content.version
  spli splunkbase search aws`,
		Version: fmt.Sprintf("%s (Git SHA %s)", semverPattern.FindString(version), commit),
		Args:    cobra.NoArgs,
		// Errors are printed once, by Execute.
		SilenceErrors: true,
		// By the time a command runs its arguments are valid, so a failure
		// is not a usage error.
		PersistentPreRun: func(cmd *cobra.Command, _ []string) { cmd.SilenceUsage = true },
		// Without a command there is nothing to do but explain what there is.
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	root.AddCommand(
		newConfigureCmd(),
		newProfileCmd(),
		newAppCmd(),
		newServerInfoCmd(),
		newServerRolesCmd(),
		newMessagesCmd(),
		newRestartCmd(),
		newRestartUICmd(),
		newRefreshCmd(),
		newBumpCmd(),
		newAppInspectCmd(),
		newSplunkbaseCmd(),
		newUpdateCmd(),
		newVersionCmd(),
		newDocsCmd(),
	)
	finishHelp(root)
	finishCompletions(root)
	return root
}

// Execute runs spli and returns its exit code.
func Execute(version, commit string) int {
	if err := NewRootCmd(version, commit).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 1
	}
	return 0
}

// splunkClient returns a client for the active profile.
func splunkClient() (*splunk.Client, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	profile := cfg.ActiveProfile()
	client, err := splunk.New(splunk.Options{
		Host:        cfg.Get(profile, "host"),
		AdminPort:   cfg.Get(profile, "admin_port"),
		WebPort:     cfg.Get(profile, "web_port"),
		WebProtocol: cfg.Get(profile, "protocol"),
		Username:    cfg.Get(profile, "username"),
		Password:    cfg.Get(profile, "password"),
	})
	if err != nil {
		return nil, fmt.Errorf("profile %q: %w; run `spli configure`", profile, err)
	}
	return client, nil
}

// addJSONPath adds the --jsonpath flag, which selects what printJSON prints.
func addJSONPath(cmd *cobra.Command, defaultPath string) {
	cmd.Flags().String("jsonpath", defaultPath, "Part of the output to print, as a gjson path")
}

// printJSON prints the part of a JSON document selected by --jsonpath.
func printJSON(cmd *cobra.Command, document []byte) error {
	path, err := cmd.Flags().GetString("jsonpath")
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(cmd.OutOrStdout(), gjson.GetBytes(document, path).String())
	return err
}
