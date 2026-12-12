package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// complete asks spli what it offers for a command line: args are its words
// after "spli", the last one being the word under the cursor. It returns the
// candidates and what the shell is told to do besides.
func complete(t *testing.T, args ...string) ([]string, cobra.ShellCompDirective) {
	t.Helper()
	out, err := run(t, "", append([]string{cobra.ShellCompNoDescRequestCmd}, args...)...)
	require.NoError(t, err)

	lines := strings.Split(out, "\n")
	last := lines[len(lines)-1]
	require.True(t, strings.HasPrefix(last, ":"), "no directive in %q", out)
	directive, err := strconv.Atoi(last[1:])
	require.NoError(t, err)
	return lines[:len(lines)-1], cobra.ShellCompDirective(directive)
}

const (
	noFiles    = cobra.ShellCompDirectiveNoFileComp
	filesByExt = cobra.ShellCompDirectiveFilterFileExt
	anyFile    = cobra.ShellCompDirectiveDefault // the shell's own file completion
	dirsOnly   = cobra.ShellCompDirectiveFilterDirs
)

func TestCompletion_ScriptForEveryShell(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		t.Run(shell, func(t *testing.T) {
			script, err := run(t, "", "completion", shell)
			require.NoError(t, err)
			assert.Contains(t, script, "spli")
			assert.Contains(t, script, cobra.ShellCompRequestCmd, "the script must call back into spli")
		})
	}
}

func TestCompletion_Commands(t *testing.T) {
	isolate(t)

	all, directive := complete(t, "")
	assert.Subset(t, all, []string{"app", "appinspect", "configure", "completion", "profile", "splunkbase"})
	assert.Equal(t, noFiles, directive)

	matching, _ := complete(t, "sp")
	assert.Equal(t, []string{"splunkbase"}, matching)

	nested, _ := complete(t, "splunkbase", "app", "owner", "")
	assert.ElementsMatch(t, []string{"set", "update"}, nested)

	// With descriptions, which shells show next to each candidate.
	out, err := run(t, "", cobra.ShellCompRequestCmd, "ap")
	require.NoError(t, err)
	assert.Contains(t, out, "app\tManage the apps installed on the instance")
}

func TestCompletion_Profiles(t *testing.T) {
	path := isolate(t)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	require.NoError(t, os.WriteFile(path, []byte("active_profile = dev\n\n[dev]\nhost = a\n\n[prod]\nhost = b\n"), 0o600))

	profiles, directive := complete(t, "profile", "")
	assert.Equal(t, []string{"dev", "prod"}, profiles)
	assert.Equal(t, noFiles, directive)

	second, directive := complete(t, "profile", "dev", "")
	assert.Empty(t, second, "profile takes a single name")
	assert.Equal(t, noFiles, directive)

	forFlag, _ := complete(t, "configure", "--profile", "")
	assert.Equal(t, []string{"dev", "prod"}, forFlag)

	protocols, directive := complete(t, "configure", "--webproto", "")
	assert.Equal(t, []string{"http", "https"}, protocols)
	assert.Equal(t, noFiles, directive)
}

func TestCompletion_NoConfigFile(t *testing.T) {
	path := isolate(t)

	profiles, directive := complete(t, "profile", "")
	assert.Empty(t, profiles)
	assert.Equal(t, noFiles, directive)
	assert.NoFileExists(t, path, "completing must not create the config file")
}

func TestCompletion_InstalledApps(t *testing.T) {
	fakeSplunk(t, "search", "my_app", "splunk_httpinput")

	for _, command := range []string{"info", "delete", "rm"} {
		apps, directive := complete(t, "app", command, "")
		assert.ElementsMatch(t, []string{"search", "my_app", "splunk_httpinput"}, apps, command)
		assert.Equal(t, noFiles, directive)
	}

	second, _ := complete(t, "app", "info", "search", "")
	assert.Empty(t, second)

	created, directive := complete(t, "app", "create", "")
	assert.Empty(t, created, "a new app has no name to offer")
	assert.Equal(t, noFiles, directive)
}

// Splunk returns 30 entries of a collection unless asked for more.
func TestCompletion_OffersAppsBeyondSplunksFirstPage(t *testing.T) {
	var names []string
	for i := range 35 {
		names = append(names, fmt.Sprintf("app_%02d", i))
	}
	fakeSplunk(t, names...)

	apps, _ := complete(t, "app", "info", "")
	assert.ElementsMatch(t, names, apps)

	listed, err := run(t, "", "app", "list", "--jsonpath", "entry.#")
	require.NoError(t, err)
	assert.Equal(t, "35", listed)
}

func TestCompletion_InstanceThatDoesNotAnswer(t *testing.T) {
	isolate(t)
	// Nothing listens here, and nothing is configured in the second case.
	t.Setenv("SPLUNK_HOST", "127.0.0.1")
	t.Setenv("SPLUNK_ADMIN_PORT", "1")
	t.Setenv("SPLUNK_USERNAME", "admin")
	t.Setenv("SPLUNK_PASSWORD", "x")
	apps, directive := complete(t, "app", "info", "")
	assert.Empty(t, apps)
	assert.Equal(t, noFiles, directive)

	isolate(t)
	apps, directive = complete(t, "app", "delete", "")
	assert.Empty(t, apps)
	assert.Equal(t, noFiles, directive)
}

func TestCompletion_Files(t *testing.T) {
	isolate(t)
	packages := []string{"tgz", "tar.gz", "spl", "zip"}

	tests := []struct {
		line      []string
		offered   []string
		directive cobra.ShellCompDirective
	}{
		{[]string{"app", "upload", ""}, packages, filesByExt},
		{[]string{"app", "upload", "a.tgz", ""}, nil, noFiles},
		{[]string{"appinspect", "--app", ""}, []string{"tgz", "gz", "spl", "zip", "tar"}, filesByExt},
		{[]string{"inspect", "--app", ""}, []string{"tgz", "gz", "spl", "zip", "tar"}, filesByExt}, // the old name
		{[]string{"appinspect", "--html-report", ""}, []string{"html"}, filesByExt},
		{[]string{"appinspect", "--expect-file", ""}, []string{"yaml", "yml"}, filesByExt},
		{[]string{"splunkbase", "upload", ""}, nil, noFiles}, // the app ID
		{[]string{"splunkbase", "upload", "10886", ""}, packages, filesByExt},
		{[]string{"splunkbase", "icon", "upload", "10886", "--file", ""}, nil, anyFile},
		{[]string{"splunkbase", "screenshot", "upload", "10886", "--file", ""}, nil, anyFile},
		{[]string{"splunkbase", "release", "download", "10886", "1.0.0", "--output", ""}, nil, anyFile},
		{[]string{"splunkbase", "publish", ""}, packages, filesByExt},
		{[]string{"splunkbase", "publish", "--file", ""}, []string{"yaml", "yml"}, filesByExt},
		{[]string{"docs", "--path", ""}, nil, dirsOnly},
	}
	for _, tt := range tests {
		offered, directive := complete(t, tt.line...)
		assert.Equal(t, tt.offered, emptyAsNil(offered), tt.line)
		assert.Equal(t, tt.directive, directive, tt.line)
	}
}

func TestCompletion_SplunkbaseFlags(t *testing.T) {
	isolate(t)

	tests := []struct {
		line    []string
		offered []string
	}{
		{[]string{"splunkbase", "app", "stats", "10886", "--chart-type", ""}, []string{"bar", "donut"}},
		{[]string{"splunkbase", "invitation", "create", "--role", ""}, []string{"EDITOR", "DOWNLOADER"}},
		{[]string{"splunkbase", "owner-transfer", "update", "id", "--event", ""}, []string{"accept", "cancel"}},
		{[]string{"splunkbase", "app", "create", "--app-type", ""}, []string{"app", "addon", "connector"}},
		{[]string{"splunkbase", "app", "list", "--cloud-compatible", ""}, []string{"false", "true"}},
		// Free text, an app ID, and JSON: nothing to offer, and no file names either.
		{[]string{"splunkbase", "app", "list", "--query", ""}, nil},
		{[]string{"splunkbase", "app", "get", ""}, nil},
		{[]string{"splunkbase", "app", "update", "10886", "--data", ""}, nil},
		{[]string{"serverinfo", "--jsonpath", ""}, nil},
	}
	for _, tt := range tests {
		offered, directive := complete(t, tt.line...)
		assert.Equal(t, tt.offered, emptyAsNil(offered), tt.line)
		assert.Equal(t, noFiles, directive, tt.line)
	}

	// A required flag is offered even before a dash is typed.
	required, _ := complete(t, "splunkbase", "app", "namecheck", "")
	assert.Equal(t, []string{"--name"}, required)
}

// Every argument and every flag that takes a value must say what it
// completes to; otherwise the shell falls back to offering file names.
func TestCompletion_NothingFallsBackToFileNames(t *testing.T) {
	var visit func(cmd *cobra.Command)
	visit = func(cmd *cobra.Command) {
		assert.NotNil(t, cmd.ValidArgsFunction, "%s: arguments", cmd.CommandPath())
		cmd.LocalFlags().VisitAll(func(flag *pflag.Flag) {
			_, files := flag.Annotations[cobra.BashCompFilenameExt]
			_, dirs := flag.Annotations[cobra.BashCompSubdirsInDir]
			_, custom := cmd.GetFlagCompletionFunc(flag.Name)
			assert.True(t, files || dirs || custom || flag.Value.Type() == "bool", "%s --%s", cmd.CommandPath(), flag.Name)
		})
		for _, sub := range cmd.Commands() {
			visit(sub)
		}
	}
	visit(NewRootCmd("1.2.3", "abc123"))
}

func emptyAsNil(items []string) []string {
	if len(items) == 0 {
		return nil
	}
	return items
}
