package cmd

import (
	"cmp"
	"context"
	"time"

	"github.com/cicd-toolkit/spli/pkg/config"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/tidwall/gjson"
)

// Shell completion. cobra supplies the `completion` command, which prints the
// script a shell loads, and completes command and flag names by itself. This
// file adds the values: profiles, installed apps, package files and the fixed
// choices of flags.

// completionTimeout bounds a completion that asks the Splunk instance: a
// shell waiting on the Tab key must not hang on an unreachable host.
const completionTimeout = 3 * time.Second

// packageExtensions are the file types an app package comes in.
var packageExtensions = []string{"tgz", "tar.gz", "spl", "zip"}

// completeProfiles offers the profiles of the config file as first argument.
func completeProfiles(_ *cobra.Command, args []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	cfg, err := config.Load()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	return cfg.Profiles(), cobra.ShellCompDirectiveNoFileComp
}

// completeInstalledApps offers the apps installed on the instance of the
// active profile as first argument. An instance that is not configured or
// does not answer offers nothing.
func completeInstalledApps(cmd *cobra.Command, args []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	client, err := splunkClient()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	ctx, cancel := context.WithTimeout(cmp.Or(cmd.Context(), context.Background()), completionTimeout)
	defer cancel()
	apps, err := client.Apps(ctx)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	var names []cobra.Completion
	for _, name := range gjson.GetBytes(apps, "entry.#.name").Array() {
		names = append(names, name.String())
	}
	return names, cobra.ShellCompDirectiveNoFileComp
}

// completePackageAt offers app package files as the argument at position,
// counted from zero, and nothing for the other arguments.
func completePackageAt(position int) cobra.CompletionFunc {
	return func(_ *cobra.Command, args []string, _ string) ([]cobra.Completion, cobra.ShellCompDirective) {
		if len(args) != position {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return packageExtensions, cobra.ShellCompDirectiveFilterFileExt
	}
}

// completeFlag sets the completion of a flag's value.
func completeFlag(cmd *cobra.Command, flag string, complete cobra.CompletionFunc) {
	// The only error is a flag that does not exist, which the tests catch.
	_ = cmd.RegisterFlagCompletionFunc(flag, complete)
}

// completeFlagChoices offers a fixed set of values for a flag.
func completeFlagChoices(cmd *cobra.Command, flag string, choices ...string) {
	completeFlag(cmd, flag, cobra.FixedCompletions(choices, cobra.ShellCompDirectiveNoFileComp))
}

// finishCompletions stops the shell from offering file names where none is
// expected: by default it does so for every argument and flag value that has
// no completion of its own. Flags marked as file or directory names keep it.
func finishCompletions(cmd *cobra.Command) {
	if cmd.ValidArgsFunction == nil && len(cmd.ValidArgs) == 0 {
		cmd.ValidArgsFunction = cobra.NoFileCompletions
	}
	cmd.LocalFlags().VisitAll(func(flag *pflag.Flag) {
		_, files := flag.Annotations[cobra.BashCompFilenameExt]
		_, dirs := flag.Annotations[cobra.BashCompSubdirsInDir]
		_, custom := cmd.GetFlagCompletionFunc(flag.Name)
		if files || dirs || custom || flag.Value.Type() == "bool" {
			return
		}
		completeFlag(cmd, flag.Name, cobra.NoFileCompletions)
	})
	for _, sub := range cmd.Commands() {
		finishCompletions(sub)
	}
}
