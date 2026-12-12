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
		Short: "Validate an app package with AppInspect",
		Long: `Send an app package to the Splunk AppInspect API, wait for the validation to
finish and save its report as AppInspect_response.html in the current directory.

A validation without failures succeeds. One with failures succeeds only if the
failed checks are exactly those listed, as top-level keys, in the file
.appinspect_api.expect.yaml of the current directory.

The splunk.com account comes from --username and --password, else from the
environment variables SPLUNKBASE_USERNAME and SPLUNKBASE_PASSWORD, else from
the config file ("spli splunkbase setup"), else it is asked for.`,
		Example: `  spli inspect --app my_app-1.0.0.tgz
  spli inspect --app my_app-1.0.0.tgz --included-tags cloud --excluded-tags deprecated
  spli inspect --app my_app-1.0.0.tgz --username me --password ...`,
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
	_ = cmd.MarkFlagFilename("app", packageExtensions...)
	cmd.Flags().StringVarP(&includedTags, "included-tags", "i", "", "Tags of the checks to run, separated by commas")
	cmd.Flags().StringVarP(&excludedTags, "excluded-tags", "e", "", "Tags of the checks to skip, separated by commas")
	cmd.Flags().StringVarP(&username, "username", "u", "", "Username on splunk.com (default: SPLUNKBASE_USERNAME, else the config)")
	cmd.Flags().StringVarP(&password, "password", "p", "", "Password on splunk.com (default: SPLUNKBASE_PASSWORD, else the config)")
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Prefix each progress message with INFO:")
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
