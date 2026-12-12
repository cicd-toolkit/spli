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
compares them against expected failures in .appinspect_api.expect.yaml file.`,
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
	cmd.Flags().StringVarP(&username, "username", "u", "", "Splunk username (uses config if not provided)")
	cmd.Flags().StringVarP(&password, "password", "p", "", "Splunk password (uses config if not provided)")
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")
	_ = cmd.MarkFlagRequired("app")

	return cmd
}

// splunkbaseCredentials fills in whichever credential is empty, first from the
// config (or its SPLUNK_SPLUNKBASE_* environment overrides), then by prompting.
func splunkbaseCredentials(cmd *cobra.Command, username, password string) (string, string, error) {
	if username == "" || password == "" {
		cfg, err := config.Load()
		if err != nil {
			return "", "", err
		}
		username = cmp.Or(username, cfg.Get(splunkbaseProfile, "splunkbase_username"))
		password = cmp.Or(password, cfg.Get(splunkbaseProfile, "splunkbase_password"))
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
