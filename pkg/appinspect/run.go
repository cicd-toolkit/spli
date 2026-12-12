package appinspect

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
)

// DefaultHTMLReport is where Run saves the HTML report.
const DefaultHTMLReport = "AppInspect_response.html"

// Options describes one validation run.
type Options struct {
	AppPath  string
	Username string
	Password string
	Tags     Tags

	HTMLReportPath string // defaults to DefaultHTMLReport
	ExpectPath     string // defaults to DefaultExpectFile
}

// Run validates an app package: it logs in, submits the package, waits for the
// result and saves the HTML report. If the result has errors or failures, the
// failed checks must be exactly those of the expect file.
//
// The status of the finished validation is returned whenever there is one,
// also along with the error of a validation that did not pass.
func Run(ctx context.Context, c *Client, o Options) (*Status, error) {
	htmlPath := cmp.Or(o.HTMLReportPath, DefaultHTMLReport)
	expectPath := cmp.Or(o.ExpectPath, DefaultExpectFile)

	if _, err := os.Stat(o.AppPath); err != nil {
		return nil, fmt.Errorf("app package: %w", err)
	}

	if err := c.Login(ctx, o.Username, o.Password); err != nil {
		return nil, fmt.Errorf("logging in to splunk.com: %w", err)
	}
	c.logf("Logged in to splunk.com as %s", o.Username)

	c.debugf("Tags of the checks to run: %s; to skip: %s", cmp.Or(o.Tags.Included, "the default"), cmp.Or(o.Tags.Excluded, "none"))
	requestID, err := c.Submit(ctx, o.AppPath, o.Tags)
	if err != nil {
		return nil, fmt.Errorf("submitting the package: %w", err)
	}
	c.logf("Submitted %s for validation, request %s", o.AppPath, requestID)

	status, err := c.WaitForResult(ctx, requestID)
	if err != nil {
		return nil, fmt.Errorf("waiting for the validation: %w", err)
	}
	c.logf("Validation finished: %s", status.Info)

	if err := saveHTMLReport(ctx, c, requestID, htmlPath); err != nil {
		c.logf("Warning: the HTML report was not saved: %v", err)
	}

	if status.Info.HasIssues() {
		if err := checkExpectedFailures(ctx, c, requestID, expectPath); err != nil {
			return status, err
		}
	}
	return status, nil
}

func saveHTMLReport(ctx context.Context, c *Client, requestID, path string) error {
	html, err := c.HTMLReport(ctx, requestID)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, html, 0o644); err != nil {
		return err
	}
	c.logf("HTML report saved to %s", path)
	return nil
}

// checkExpectedFailures fails unless the checks that failed are exactly the
// ones listed in the expect file.
func checkExpectedFailures(ctx context.Context, c *Client, requestID, expectPath string) error {
	report, err := c.JSONReport(ctx, requestID)
	if err != nil {
		return fmt.Errorf("downloading the JSON report: %w", err)
	}

	var failures []string
	for _, check := range report.Failures() {
		failures = append(failures, check.Name)
		c.logf("Failed check: %s", check.Name)
		for _, msg := range check.Messages {
			c.logf("    %s", strings.ReplaceAll(strings.TrimSpace(msg.Message), "\n", "\n    "))
		}
	}
	slices.Sort(failures)

	expected, err := ReadExpected(expectPath)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%d check(s) failed: %s; to accept them, list them as keys in %s",
			len(failures), strings.Join(failures, ", "), expectPath)
	}
	if err != nil {
		return fmt.Errorf("reading the expect file: %w", err)
	}

	if !slices.Equal(failures, expected) {
		unexpected, passed := difference(failures, expected), difference(expected, failures)
		var parts []string
		if len(unexpected) > 0 {
			parts = append(parts, "failed but not expected: "+strings.Join(unexpected, ", "))
		}
		if len(passed) > 0 {
			parts = append(parts, "expected to fail but did not: "+strings.Join(passed, ", "))
		}
		return fmt.Errorf("the failed checks differ from %s: %s", expectPath, strings.Join(parts, "; "))
	}

	c.logf("The %d failed check(s) are the ones %s expects", len(failures), expectPath)
	return nil
}

// difference returns the items of a that are not in b.
func difference(a, b []string) []string {
	var out []string
	for _, item := range a {
		if !slices.Contains(b, item) {
			out = append(out, item)
		}
	}
	return out
}
