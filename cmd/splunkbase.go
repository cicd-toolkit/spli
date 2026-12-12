package cmd

import (
	"fmt"

	"github.com/cicd-toolkit/spli/pkg/config"
	"github.com/cicd-toolkit/spli/pkg/splunkbase"
	"github.com/spf13/cobra"
)

// splunkbaseProfile is the config section holding the Splunkbase account.
const splunkbaseProfile = config.DefaultProfile

func newSplunkbaseCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "splunkbase",
		Short:   "Work with Splunkbase",
		Long:    "Search, inspect and publish apps on Splunkbase through its v2 REST API.",
		Aliases: []string{"sb"},
	}
	cmd.AddCommand(newSplunkbaseSetupCmd(), newSplunkbaseSearchCmd())
	addSplunkbaseAPICommands(cmd)
	return cmd
}

func newSplunkbaseSetupCmd() *cobra.Command {
	var username, password string
	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Store the Splunkbase account",
		Long:  "Store the splunk.com username and password used for Splunkbase and AppInspect in ~/.spli/config.",
		Args:  cobra.NoArgs,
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
	cmd.Flags().StringVarP(&username, "username", "n", "", "Username for login")
	cmd.Flags().StringVarP(&password, "password", "p", "", "Password for login")
	return cmd
}

func newSplunkbaseSearchCmd() *cobra.Command {
	var limit int
	cmd := &cobra.Command{
		Use:   "search <text>",
		Short: "Search Splunkbase apps by name or description",
		Long:  "Search Splunkbase apps by name or description and print their names and IDs. `splunkbase app list` offers every filter.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			list, ok := splunkbase.Lookup("app", "list")
			if !ok {
				return fmt.Errorf("the app list endpoint is not in the Splunkbase catalogue")
			}
			client, loggedIn, err := newSplunkbaseClient(cmd, false) // the search is public
			if err != nil {
				return err
			}
			resp, err := client.Call(cmd.Context(), list, splunkbase.Request{
				Query: map[string]any{"query": args[0], "limit": limit, "order": "relevance"},
			})
			if err != nil {
				return sbHint(err, loggedIn)
			}
			return printJSON(cmd, resp.Body)
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 10, "maximum number of apps to print")
	addJSONPath(cmd, "results.#.{name:app_name,app_id,id}|@pretty")
	return cmd
}
