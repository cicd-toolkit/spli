package cmd

import (
	"cmp"

	"github.com/cicd-toolkit/spli/pkg/appinspect"
	"github.com/cicd-toolkit/spli/pkg/config"
	"github.com/spf13/cobra"
)

func newInspectCmd() *cobra.Command {
	var (
		appPath      string
		includedTags string
		excludedTags string
		username     string
		password     string
		verbose      bool
	)

	cmd := &cobra.Command{
		Use:   "inspect",
		Short: "Run Splunk AppInspect API validation",
		Long: `Run Splunk AppInspect API validation on an app package.

This command submits an app package to the Splunk AppInspect API for validation,
waits for the results, and downloads the report. If failures are detected, it
compares them against expected failures in .appinspect_api.expect.yaml file.

The splunk.com account comes from --username and --password, else from the
environment variables SPLUNKBASE_USERNAME and SPLUNKBASE_PASSWORD, else from
the config file ("spli splunkbase setup"), else it is asked for.`,
		Example: `# Run AppInspect validation on an app
spli inspect --app myapp.tar.gz

# Run with specific tags
spli inspect --app myapp.tar.gz --included-tags cloud --excluded-tags deprecated

# Run with explicit credentials
spli inspect --app myapp.tar.gz --username myuser --password mypass`,
		RunE: func(cmd *cobra.Command, args []string) error {
			username, password, err := splunkbaseCredentials(cmd, username, password)
			if err != nil {
				return err
			}

			prefix := ""
			if verbose {
				prefix = "INFO: "
			}
			client := appinspect.New(appinspect.WithLogf(func(format string, args ...any) {
				cmd.Printf(prefix+format+"\n", args...)
			}))

			return appinspect.Run(cmd.Context(), client, appinspect.Options{
				AppPath:  appPath,
				Username: username,
				Password: password,
				Tags:     appinspect.Tags{Included: includedTags, Excluded: excludedTags},
			})
		},
	}

	cmd.Flags().StringVarP(&appPath, "app", "a", "", "Path to the app package file (required)")
	cmd.Flags().StringVarP(&includedTags, "included-tags", "i", "", "Tags to include in validation")
	cmd.Flags().StringVarP(&excludedTags, "excluded-tags", "e", "", "Tags to exclude from validation")
	cmd.Flags().StringVarP(&username, "username", "u", "", "splunk.com username (default: SPLUNKBASE_USERNAME, else the config)")
	cmd.Flags().StringVarP(&password, "password", "p", "", "splunk.com password (default: SPLUNKBASE_PASSWORD, else the config)")
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")
	_ = cmd.MarkFlagRequired("app")

	return cmd
}

// splunkbaseCredentials fills in whichever credential is empty: from
// SPLUNKBASE_USERNAME / SPLUNKBASE_PASSWORD, else from the config file, else by
// prompting.
func splunkbaseCredentials(cmd *cobra.Command, username, password string) (string, string, error) {
	if username == "" || password == "" {
		cfg, err := config.Load()
		if err != nil {
			return "", "", err
		}
		username = cmp.Or(username, splunkbaseSetting(cfg, "username"))
		password = cmp.Or(password, splunkbaseSetting(cfg, "password"))
	}

	var err error
	if username == "" {
		if username, err = promptLine(cmd, "Username"); err != nil {
			return "", "", err
		}
	}
	if password == "" {
		if password, err = promptSecret(cmd, "Password"); err != nil {
			return "", "", err
		}
	}
	return username, password, nil
}
