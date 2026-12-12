package cmd

import (
	"strings"
	"testing"
	"unicode"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
)

// spliCommands returns every command of spli, without the ones cobra adds.
func spliCommands() []*cobra.Command {
	var all []*cobra.Command
	var visit func(cmd *cobra.Command)
	visit = func(cmd *cobra.Command) {
		all = append(all, cmd)
		for _, sub := range cmd.Commands() {
			visit(sub)
		}
	}
	visit(NewRootCmd("1.2.3", "abc123"))
	return all
}

func TestHelp_EveryCommandIsDescribed(t *testing.T) {
	for _, cmd := range spliCommands() {
		name := cmd.CommandPath()

		// The one-liner shown in the parent's list of commands.
		assert.NotEmpty(t, cmd.Short, name)
		assert.LessOrEqual(t, len(cmd.Short), 65, "%s: %q is too long for a list", name, cmd.Short)
		assert.False(t, strings.HasSuffix(cmd.Short, "."), "%s: %q", name, cmd.Short)
		assert.True(t, unicode.IsUpper([]rune(cmd.Short)[0]), "%s: %q", name, cmd.Short)

		// A command that does something says more than its one-liner.
		if cmd.Runnable() && cmd.HasParent() && cmd.Name() != "version" {
			assert.NotEmpty(t, cmd.Long, name)
			assert.NotEqual(t, cmd.Short+".", strings.SplitN(cmd.Long, "\n", 2)[0], "%s: the description only repeats the one-liner", name)
		}
		for line := range strings.SplitSeq(cmd.Long, "\n") {
			assert.LessOrEqual(t, len(line), helpWidth, "%s: line too long: %q", name, line)
		}
		for line := range strings.SplitSeq(cmd.Example, "\n") {
			if line != "" {
				assert.True(t, strings.HasPrefix(line, "  spli "), "%s: example %q", name, line)
			}
		}
	}
}

// Two commands listed together must not read the same.
func TestHelp_SiblingsAreToldApart(t *testing.T) {
	for _, cmd := range spliCommands() {
		seen := map[string]string{}
		for _, sub := range cmd.Commands() {
			if other, dup := seen[sub.Short]; dup && sub.Name() != "info" && other != "info" { // "info" is a shortcut for "app get"
				t.Errorf("%s: %q and %q are both described as %q", cmd.CommandPath(), other, sub.Name(), sub.Short)
			}
			seen[sub.Short] = sub.Name()
		}
	}
}

func TestHelp_EveryFlagIsDescribed(t *testing.T) {
	for _, cmd := range spliCommands() {
		cmd.LocalFlags().VisitAll(func(flag *pflag.Flag) {
			name := cmd.CommandPath() + " --" + flag.Name
			if assert.NotEmpty(t, flag.Usage, name) {
				assert.True(t, unicode.IsUpper([]rune(flag.Usage)[0]), "%s: %q", name, flag.Usage)
				assert.False(t, strings.HasSuffix(flag.Usage, "."), "%s: %q", name, flag.Usage)
			}
		})
	}
}

func TestHelp_BuiltInFlags(t *testing.T) {
	out, err := run(t, "", "app", "list", "--help")
	assert.NoError(t, err)
	assert.Contains(t, out, "Show help for list")

	out, err = run(t, "", "--help")
	assert.NoError(t, err)
	assert.Contains(t, out, "Print the version of spli")
	assert.Contains(t, out, "Show help for spli")
}

func TestWrapText(t *testing.T) {
	text := "one two three four five six\n\n  kept   as it is, however long it gets\nseven eight"
	assert.Equal(t, "one two three\nfour five six\n\n  kept   as it is, however long it gets\nseven eight", wrapText(text, 14))
	assert.Equal(t, "", wrapText("", 10))
	assert.Equal(t, "averyveryverylongword\nx", wrapText("averyveryverylongword x", 5))
}
