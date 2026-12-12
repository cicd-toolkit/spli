package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/cobra/doc"
)

// Commands about spli itself: version, update, docs.

const (
	latestReleaseURL = "https://api.github.com/repos/cicd-toolkit/spli/releases/latest"
	installCommand   = "curl -sSL https://raw.githubusercontent.com/cicd-toolkit/spli/master/scripts/install | bash"
)

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version of spli",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), cmd.Root().Version)
			return err
		},
	}
}

func newUpdateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "update",
		Short: "Check for a newer version of spli",
		Long:  "Compare this version of spli with the latest release on GitHub and, if that one is newer, print the command that installs it. Nothing is installed.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			latest, err := latestRelease(cmd.Context(), latestReleaseURL)
			if err != nil {
				return fmt.Errorf("checking the latest release: %w", err)
			}
			out := cmd.OutOrStdout()
			current := semverPattern.FindString(cmd.Root().Version)
			if latest == current {
				_, err = fmt.Fprintln(out, "Nothing to update")
				return err
			}
			fmt.Fprintln(out, "Your version      :", current)
			fmt.Fprintln(out, "New version found :", latest)
			_, err = fmt.Fprintln(out, installCommand)
			return err
		},
	}
}

// latestRelease returns the name of the latest GitHub release.
func latestRelease(ctx context.Context, url string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub answered %s", resp.Status)
	}
	var release struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return "", fmt.Errorf("decoding the release: %w", err)
	}
	return release.Name, nil
}

func newDocsCmd() *cobra.Command {
	var path string
	cmd := &cobra.Command{
		Use:   "docs",
		Short: "Generate the command reference in Markdown",
		Long:  "Write one Markdown page per command, with its description, usage and flags, to the directory given in --path.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if info, err := os.Stat(path); err != nil || !info.IsDir() {
				return fmt.Errorf("--path %s is not an existing directory", path)
			}
			root := cmd.Root()
			root.DisableAutoGenTag = true
			return doc.GenMarkdownTree(root, path)
		},
	}
	cmd.Flags().StringVarP(&path, "path", "p", "docs", "Existing directory to write the Markdown files to")
	_ = cmd.MarkFlagDirname("path")
	return cmd
}
