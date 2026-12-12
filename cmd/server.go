package cmd

import (
	"context"
	"fmt"

	"github.com/cicd-toolkit/spli/pkg/splunk"
	"github.com/spf13/cobra"
)

// jsonCmd builds a command that prints the JSON one client call returns,
// filtered by --jsonpath.
func jsonCmd(use, short, long, defaultPath string, call func(*splunk.Client, context.Context) ([]byte, error)) *cobra.Command {
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Long:  long,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := splunkClient()
			if err != nil {
				return err
			}
			document, err := call(client, cmd.Context())
			if err != nil {
				return err
			}
			return printJSON(cmd, document)
		},
	}
	addJSONPath(cmd, defaultPath)
	return cmd
}

func newServerInfoCmd() *cobra.Command {
	return jsonCmd("serverinfo", "Show the instance's server information",
		"Print the server/info entry of the instance: version, roles, license and hardware.\n\n"+
			"For example, the version alone:\n\n  spli serverinfo --jsonpath entry.0.content.version",
		"@pretty", (*splunk.Client).ServerInfo)
}

func newServerRolesCmd() *cobra.Command {
	return jsonCmd("server_roles", "Show the instance's server roles",
		"Print the current server roles of the instance.",
		"entry.0.content.server_roles|@pretty", (*splunk.Client).ServerInfo)
}

func newRestartCmd() *cobra.Command {
	return jsonCmd("restart", "Restart splunkd",
		"Restart splunkd, the Splunk server, and with it Splunk Web. The command returns as soon as the restart is requested.", "@pretty", (*splunk.Client).Restart)
}

func newRestartUICmd() *cobra.Command {
	return jsonCmd("restartui", "Restart Splunk Web",
		"Restart Splunk Web only, leaving splunkd running.", "@pretty", (*splunk.Client).RestartWebUI)
}

func newMessagesCmd() *cobra.Command {
	cmd := jsonCmd("messages", "Show the system messages",
		"Print the system messages that Splunk Web shows in its Messages menu, such as a pending restart.\n\n"+
			"For example, their severities alone:\n\n"+
			`  spli messages --jsonpath "entry.#.content.severity|@pretty"`,
		"entry.#.content|@pretty", (*splunk.Client).Messages)
	cmd.Aliases = []string{"message", "msg", "messsage"} // "messsage" was the command's original name
	return cmd
}

func newRefreshCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "refresh",
		Short: "Reload the configuration without a restart",
		Long:  "Reload the configuration of every endpoint that can be refreshed, like the /debug/refresh page of Splunk Web. Changes that need a restart still need one.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := splunkClient()
			if err != nil {
				return err
			}
			report, err := client.Refresh(cmd.Context())
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), report)
			return err
		},
	}
}

func newBumpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "bump",
		Short: "Make browsers reload Splunk Web's static files",
		Long:  "Increment the version of Splunk Web's static assets, like the /_bump page, so browsers reload cached JavaScript and CSS.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := splunkClient()
			if err != nil {
				return err
			}
			version, err := client.Bump(cmd.Context())
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), "Bumped version:", version)
			return err
		},
	}
}
