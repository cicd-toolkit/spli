package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newAppCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "app",
		Short: "Manage the apps installed on the instance",
	}
	cmd.AddCommand(newAppListCmd(), newAppInfoCmd(), newAppCreateCmd(), newAppDeleteCmd(), newAppUploadCmd())
	return cmd
}

func newAppListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List the installed apps",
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
		Args:  cobra.ExactArgs(1),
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
		Use:   "create <app>",
		Short: "Create an empty app",
		Args:  cobra.ExactArgs(1),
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
		Use:     "delete <app>",
		Short:   "Delete an installed app",
		Aliases: []string{"del", "rm"},
		Args:    cobra.ExactArgs(1),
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
	cmd.Flags().BoolVar(&yes, "yes", false, "confirm deletion")
	addJSONPath(cmd, "@pretty")
	return cmd
}

func newAppUploadCmd() *cobra.Command {
	var upgrade bool
	cmd := &cobra.Command{
		Use:     "upload <package>",
		Short:   "Install an app from a package file",
		Long:    "Install an app from a package file (.tgz, .tar.gz, .spl or .zip), like \"Install app from file\" in Splunk Web.",
		Aliases: []string{"add", "up"},
		Args:    cobra.ExactArgs(1),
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
	cmd.Flags().BoolVar(&upgrade, "upgrade", false, "overwrite the app if it is already installed")
	return cmd
}
