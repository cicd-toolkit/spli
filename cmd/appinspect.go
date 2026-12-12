package cmd

import (
	"cmp"
	"errors"
	"fmt"
	"os"

	"github.com/cicd-toolkit/spli/pkg/appinspect"
	"github.com/cicd-toolkit/spli/pkg/config"
	"github.com/spf13/cobra"
)

// appInspectExtensions are the file types AppInspect takes a package in.
var appInspectExtensions = []string{"tgz", "gz", "spl", "zip", "tar"}

func newAppInspectCmd() *cobra.Command {
	var (
		appPath      string
		includedTags string
		excludedTags string
		username     string
		password     string
		htmlReport   string
		expectFile   string
		verbose      bool
	)

	cmd := &cobra.Command{
		Use:     "appinspect",
		Aliases: []string{"inspect"}, // the command's name up to 2.2
		Short:   "Validate an app package with AppInspect",
		Long: `Send an app package to the Splunk AppInspect API, wait for the validation to finish and save its report as an HTML page. The outcome is printed as JSON: the number of checks that ended in an error, a failure, a warning and so on. Progress goes to the standard error.

A validation without errors or failures succeeds. One with some succeeds only if the checks that failed are exactly those listed, as top-level keys, in the expect file:

  check_version_is_valid_semver: the version is set at build time
  check_kos_are_accessible:

AppInspect does not reject a tag it does not know: it then runs only a handful of checks, so compare the numbers printed with what you expect.

The splunk.com account comes from --username and --password, else from the environment variables SPLUNKBASE_USERNAME and SPLUNKBASE_PASSWORD, else from the config file ("spli splunkbase setup"), else it is asked for.`,
		Example: `  spli appinspect --app my_app-1.0.0.tgz
  spli appinspect --app my_app-1.0.0.tgz --included-tags cloud,private_app
  spli appinspect --app my_app-1.0.0.tgz --jsonpath info.failure
  spli appinspect --app my_app-1.0.0.tgz --html-report report.html --expect-file expect.yaml`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			// Before asking for an account: a mistyped path needs none.
			if _, err := os.Stat(appPath); err != nil {
				return fmt.Errorf("app package: %w", err)
			}
			username, password, err := splunkbaseCredentials(cmd, username, password)
			if err != nil {
				return err
			}

			progress := func(format string, args ...any) {
				fmt.Fprintf(cmd.ErrOrStderr(), format+"\n", args...)
			}
			opts := []appinspect.Option{appinspect.WithLogf(progress)}
			if verbose {
				opts = append(opts, appinspect.WithDebugf(progress))
			}
			// Other endpoints, for a proxy or a test double.
			if loginURL, baseURL := os.Getenv("APPINSPECT_LOGIN_URL"), os.Getenv("APPINSPECT_URL"); loginURL != "" || baseURL != "" {
				opts = append(opts, appinspect.WithEndpoints(loginURL, baseURL))
			}

			status, err := appinspect.Run(cmd.Context(), appinspect.New(opts...), appinspect.Options{
				AppPath:        appPath,
				Username:       username,
				Password:       password,
				Tags:           appinspect.Tags{Included: includedTags, Excluded: excludedTags},
				HTMLReportPath: htmlReport,
				ExpectPath:     expectFile,
			})
			// The outcome is printed even when it makes the command fail.
			if status != nil {
				if printErr := printJSON(cmd, status.Raw); printErr != nil {
					return printErr
				}
			}
			if errors.Is(err, appinspect.ErrUnauthorized) {
				return fmt.Errorf("%w\ncheck the account: --username and --password, SPLUNKBASE_USERNAME and SPLUNKBASE_PASSWORD, or `spli splunkbase setup`", err)
			}
			return err
		},
	}

	cmd.Flags().StringVarP(&appPath, "app", "a", "", "Path to the app package file (required)")
	_ = cmd.MarkFlagFilename("app", appInspectExtensions...)
	_ = cmd.MarkFlagRequired("app")
	cmd.Flags().StringVarP(&includedTags, "included-tags", "i", "", "Tags of the checks to run, separated by commas")
	cmd.Flags().StringVarP(&excludedTags, "excluded-tags", "e", "", "Tags of the checks to skip, separated by commas")
	cmd.Flags().StringVarP(&username, "username", "u", "", "Username on splunk.com (default: SPLUNKBASE_USERNAME, else the config)")
	cmd.Flags().StringVarP(&password, "password", "p", "", "Password on splunk.com (default: SPLUNKBASE_PASSWORD, else the config)")
	cmd.Flags().StringVar(&htmlReport, "html-report", appinspect.DefaultHTMLReport, "File to save the HTML report to")
	_ = cmd.MarkFlagFilename("html-report", "html")
	cmd.Flags().StringVar(&expectFile, "expect-file", appinspect.DefaultExpectFile, "File listing the checks that are allowed to fail")
	_ = cmd.MarkFlagFilename("expect-file", "yaml", "yml")
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Report every step, such as each status check")
	addJSONPath(cmd, "{request_id,status,info}|@pretty")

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
