package cmd

import (
	"cmp"
	"fmt"
	"os"
	"strings"

	"github.com/cicd-toolkit/spli/pkg/config"
	"github.com/cicd-toolkit/spli/pkg/splunkbase"
	"github.com/spf13/cobra"
)

// splunkbaseProfile is the config section holding the Splunkbase account.
const splunkbaseProfile = config.DefaultProfile

// splunkbaseSetting returns a setting of the Splunkbase account: "username",
// "password", "cookie" or "url". The environment variable SPLUNKBASE_<NAME>
// takes priority over the profile in the config file.
func splunkbaseSetting(cfg *config.Config, name string) string {
	if value := os.Getenv("SPLUNKBASE_" + strings.ToUpper(name)); value != "" {
		return value
	}
	return cfg.Get(splunkbaseProfile, "splunkbase_"+name)
}

func newSplunkbaseCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "splunkbase",
		Short: "Search, edit and publish apps on Splunkbase",
		Long: `Search, edit and publish apps on Splunkbase through its v2 REST API. There is
one command per endpoint of the API, plus "search" and "upload", which combine
several.

What anyone can see needs no account. For the rest, the splunk.com account is
taken from the environment variables SPLUNKBASE_USERNAME and
SPLUNKBASE_PASSWORD, else from the config file, where "spli splunkbase setup"
stores it.`,
		Example: `  spli splunkbase search aws
  spli splunkbase info Splunk_TA_windows
  spli splunkbase app create --draft --name "My App" --jsonpath id
  spli splunkbase upload 1234 my_app-1.0.0.tgz
  spli splunkbase release download my_app 1.0.0`,
		Aliases: []string{"sb"},
	}
	cmd.AddCommand(newSplunkbaseSetupCmd(), newSplunkbaseSearchCmd(), newSplunkbaseUploadCmd())
	addSplunkbaseAPICommands(cmd)
	return cmd
}

func newSplunkbaseSetupCmd() *cobra.Command {
	var username, password string
	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Store the splunk.com account used for Splunkbase and AppInspect",
		Long: `Store the splunk.com username and password used for Splunkbase and AppInspect
in ~/.spli/config.

The environment variables SPLUNKBASE_USERNAME and SPLUNKBASE_PASSWORD take
priority over the stored account, so nothing needs storing where they are set.

The username and the password are asked for unless given as flags.`,
		Example: `  spli splunkbase setup
  spli splunkbase setup --username me --password ...`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			var err error
			if username == "" {
				if username, err = promptLine(cmd, "Username"); err != nil {
					return err
				}
			}
			if password == "" {
				if password, err = promptSecret(cmd, "Password"); err != nil {
					return err
				}
			}

			cfg, err := config.Load()
			if err != nil {
				return err
			}
			if err := cfg.Set(splunkbaseProfile, "splunkbase_username", username); err != nil {
				return err
			}
			if err := cfg.Set(splunkbaseProfile, "splunkbase_password", password); err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), "Stored the Splunkbase account of", username)
			return err
		},
	}
	cmd.Flags().StringVarP(&username, "username", "n", "", "Username on splunk.com")
	cmd.Flags().StringVarP(&password, "password", "p", "", "Password on splunk.com")
	return cmd
}

func newSplunkbaseSearchCmd() *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "search <text>",
		Short: "Search Splunkbase apps by name or description",
		Long: `Search the published apps by name or description and print their names and
IDs, the most relevant first. "splunkbase app list" offers every filter.`,
		Example: `  spli splunkbase search aws
  spli splunkbase search "windows add-on" --limit 3`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			list, ok := splunkbase.Lookup("app", "list")
			if !ok {
				return fmt.Errorf("the app list endpoint is not in the Splunkbase catalogue")
			}
			var resp *splunkbase.Response
			err := sbCall(cmd, false, func(client *splunkbase.Client) (err error) { // the search is public
				resp, err = client.Call(cmd.Context(), list, splunkbase.Request{
					Query: map[string]any{"query": args[0], "limit": limit, "order": "relevance"},
				})
				return err
			})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp.Body)
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 10, "Maximum number of apps to print")
	addJSONPath(cmd, "results.#.{name:app_name,app_id,id}|@pretty")
	return cmd
}

func newSplunkbaseUploadCmd() *cobra.Command {
	var noWait, acceptAgreement bool
	cmd := &cobra.Command{
		Use:   "upload <app_id> <package>",
		Short: "Upload a package for an app and wait for its validation",
		Long: `Upload an app package as a new package of an app, then wait until Splunkbase
has validated it. A package that passes becomes a release of the app.

The app must exist; "splunkbase app create --draft" creates one. This runs
"presigned-url", the upload to the storage it names, "app upload" and
"package validation" in one go.

The validation result is printed. The command fails if the package is rejected.

Splunkbase only publishes apps whose owner accepted the Splunk Developer
Agreement, so the current version is accepted for the app first, in your name,
unless the app accepted it already. "splunkbase agreement get" prints the
agreement; --accept-agreement=false leaves it unaccepted.`,
		Example: `  spli splunkbase app create --draft --name "My App" --jsonpath id
  spli splunkbase upload 1234 my_app-1.0.0.tgz`,
		Args:              cobra.ExactArgs(2),
		ValidArgsFunction: completePackageAt(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			appID, path := args[0], args[1]
			if _, err := os.Stat(path); err != nil {
				return err
			}
			var validation splunkbase.Validation
			err := sbCall(cmd, true, func(client *splunkbase.Client) error {
				if acceptAgreement {
					if err := sbAcceptAgreement(cmd, client, appID); err != nil {
						return err
					}
				}
				packageID, err := client.UploadPackage(cmd.Context(), appID, path)
				if err != nil {
					return err
				}
				if noWait {
					validation.Raw = fmt.Appendf(nil, `{"id":%s}`, packageID)
					return nil
				}
				fmt.Fprintf(cmd.ErrOrStderr(), "Uploaded package %s, waiting for its validation...\n", packageID)
				validation, err = client.WaitForValidation(cmd.Context(), packageID)
				return err
			})
			if err != nil {
				return err
			}
			if err := printJSON(cmd, validation.Raw); err != nil {
				return err
			}
			if !noWait && !validation.Passed() {
				return fmt.Errorf("the package failed validation: %s", cmp.Or(strings.Join(validation.Failures, "; "), "no reason given"))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&noWait, "no-wait", false, "Print the package ID without waiting for the validation")
	cmd.Flags().BoolVar(&acceptAgreement, "accept-agreement", true, acceptAgreementHelp)
	addJSONPath(cmd, "@pretty")
	return cmd
}

const acceptAgreementHelp = "Accept the current Splunk Developer Agreement for the app, unless it is accepted already"

// sbAcceptAgreement accepts the current Splunk Developer Agreement for an app
// and says so when it does: it is a legal agreement made in the user's name.
func sbAcceptAgreement(cmd *cobra.Command, client *splunkbase.Client, appID string) error {
	version, accepted, err := client.AcceptAgreement(cmd.Context(), appID)
	if err != nil {
		return fmt.Errorf("%w\nuse --accept-agreement=false to skip this step", err)
	}
	if accepted {
		fmt.Fprintf(cmd.ErrOrStderr(), "Accepted the Splunk Developer Agreement %s for app %s\n", version, appID)
	}
	return nil
}
