package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newAppCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "app",
		Short: "Manage the apps installed on the instance",
		Long:  "List, inspect, create, delete and install the apps of the Splunk instance of the active profile.",
	}
	cmd.AddCommand(newAppListCmd(), newAppInfoCmd(), newAppCreateCmd(), newAppDeleteCmd(), newAppUploadCmd())
	return cmd
}

func newAppListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the installed apps",
		Long:  "Print the names of the apps installed on the instance. --jsonpath selects other details of them.",
		Example: `  spli app list
  spli app list --jsonpath 'entry.#.{name,version:content.version}'`,
		Aliases: []string{"ls"},
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := splunkClient()
			if err != nil {
				return err
			}
			apps, err := client.Apps(cmd.Context())
			if err != nil {
				return err
			}
			return printJSON(cmd, apps)
		},
	}
	addJSONPath(cmd, "entry.#.name|@pretty")
	return cmd
}

func newAppInfoCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "info <app>",
		Short: "Show an installed app",
		Long:  "Print the details of an app installed on the instance: its version, label, visibility and access rights.",
		Example: `  spli app info search
  spli app info search --jsonpath entry.0.content.version`,
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeInstalledApps,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := splunkClient()
			if err != nil {
				return err
			}
			app, err := client.App(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return printJSON(cmd, app)
		},
	}
	addJSONPath(cmd, "entry|@pretty")
	return cmd
}

func newAppCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "create <app>",
		Short:   "Create an empty app",
		Long:    "Create an empty app on the instance, from Splunk's barebones template.",
		Example: "  spli app create my_app",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := splunkClient()
			if err != nil {
				return err
			}
			app, err := client.CreateApp(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return printJSON(cmd, app)
		},
	}
	addJSONPath(cmd, "@pretty")
	return cmd
}

func newAppDeleteCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <app>",
		Short: "Delete an installed app",
		Long:  "Delete an app from the instance, after asking for confirmation. --yes skips the question.",
		Example: `  spli app delete my_app
  spli app delete my_app --yes`,
		Aliases:           []string{"del", "rm"},
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeInstalledApps,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !yes {
				answer, err := promptLine(cmd, fmt.Sprintf("Are you sure to delete app : %s [y/N]", args[0]))
				if err != nil {
					return err
				}
				if answer != "y" && answer != "Y" {
					return nil
				}
			}
			client, err := splunkClient()
			if err != nil {
				return err
			}
			result, err := client.DeleteApp(cmd.Context(), args[0])
			if err != nil {
				return err
			}
			return printJSON(cmd, result)
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Delete without asking for confirmation")
	addJSONPath(cmd, "@pretty")
	return cmd
}

func newAppUploadCmd() *cobra.Command {
	var upgrade bool
	cmd := &cobra.Command{
		Use:   "upload <package>",
		Short: "Install an app from a package file",
		Long: `Install an app from a package file (.tgz, .tar.gz, .spl or .zip), like
"Install app from file" in Splunk Web. Splunk refuses an app that is already
installed unless --upgrade is given.`,
		Example: `  spli app upload my_app-1.0.0.tgz
  spli app upload my_app-1.0.1.tgz --upgrade`,
		Aliases:           []string{"add", "up"},
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completePackageAt(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := splunkClient()
			if err != nil {
				return err
			}
			if err := client.UploadApp(cmd.Context(), args[0], upgrade); err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), "Uploaded", args[0])
			return err
		},
	}
	cmd.Flags().BoolVar(&upgrade, "upgrade", false, "Overwrite the app if it is already installed")
	return cmd
}
