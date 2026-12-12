package appinspect

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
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
// failed checks must match the expect file exactly.
func Run(ctx context.Context, c *Client, o Options) error {
	htmlPath := cmp.Or(o.HTMLReportPath, DefaultHTMLReport)
	expectPath := cmp.Or(o.ExpectPath, DefaultExpectFile)

	if _, err := os.Stat(o.AppPath); err != nil {
		return fmt.Errorf("app package: %w", err)
	}

	c.logf("Running Splunk AppInspect API for app_path=%s, included_tags=%s, excluded_tags=%s",
		o.AppPath, o.Tags.Included, o.Tags.Excluded)

	if err := c.Login(ctx, o.Username, o.Password); err != nil {
		return fmt.Errorf("login failed: %w", err)
	}
	c.logf("Successfully received token after login")

	c.logf("Validation payload: %v", o.Tags.form())
	requestID, err := c.Submit(ctx, o.AppPath, o.Tags)
	if err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}
	c.logf("Successfully sent package for validation")

	status, err := c.WaitForResult(ctx, requestID)
	if err != nil {
		return fmt.Errorf("submit failed: %w", err)
	}
	c.logf("Successfully submitted and validated package")
	c.logf("Report info - errors: %d, failures: %d", status.Info.Error, status.Info.Failure)

	if err := saveHTMLReport(ctx, c, requestID, htmlPath); err != nil {
		c.logf("Warning: failed to download HTML report: %v", err)
	}

	if status.Info.HasIssues() {
		c.logf("Detected errors / failures in response")
		if err := checkExpectedFailures(ctx, c, requestID, expectPath); err != nil {
			return err
		}
	}

	c.logf("AppInspect validation completed successfully")
	return nil
}

func saveHTMLReport(ctx context.Context, c *Client, requestID, path string) error {
	c.logf("Downloading report in HTML format")
	html, err := c.HTMLReport(ctx, requestID)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, html, 0o644); err != nil {
		return fmt.Errorf("writing HTML report: %w", err)
	}
	c.logf("HTML report saved to %s", path)
	return nil
}

// checkExpectedFailures fails unless the checks that failed are exactly the
// ones listed in the expect file.
func checkExpectedFailures(ctx context.Context, c *Client, requestID, expectPath string) error {
	c.logf("Comparing AppInspect failures with '%s' file", expectPath)

	c.logf("Downloading response in JSON format")
	report, err := c.JSONReport(ctx, requestID)
	if err != nil {
		return fmt.Errorf("failed to download JSON report: %w", err)
	}

	var failures []string
	for _, check := range report.Failures() {
		failures = append(failures, check.Name)
		c.logf("Failed AppInspect check for name: %s", check.Name)
		for _, msg := range check.Messages {
			c.logf("\t* %s", msg.Message)
		}
	}
	slices.Sort(failures)

	expected, err := ReadExpected(expectPath)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("expect file '%s' not found, please create it with the expected failures", expectPath)
	}
	if err != nil {
		return fmt.Errorf("failed to read expect file: %w", err)
	}

	if !slices.Equal(failures, expected) {
		c.logf("AppInspect failures: %v", failures)
		c.logf("Expected failures: %v", expected)
		return fmt.Errorf("AppInspect failures don't match '%s', check the exceptions file", expectPath)
	}

	c.logf("All failures match expected failures")
	return nil
}
