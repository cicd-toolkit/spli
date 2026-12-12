package splunkbase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// PublishOptions describes one run of Publish.
type PublishOptions struct {
	Package string // path of the app package to upload

	// The app to publish to: App is its ID. Without it the app is the one of
	// the account that is called Name, created as a draft if there is none.
	App  string
	Name string

	Listing map[string]any // listing details to set, as "app update" takes them
	Release map[string]any // details of the new release, as "release update" takes them

	AcceptAgreement bool // accept the current Splunk Developer Agreement for the app
	Submit          bool // submit the app for publication if it is a draft

	Logf func(format string, args ...any) // reports progress; may be nil
}

// PublishResult says what Publish did.
type PublishResult struct {
	App        string   `json:"app"`
	Created    bool     `json:"created"` // the app was created by this run
	Package    string   `json:"package,omitempty"`
	Release    string   `json:"release,omitempty"`
	Validation string   `json:"validation,omitempty"` // "Pass" or "Fail"
	Failures   []string `json:"failures,omitempty"`   // why the package was rejected
	Draft      bool     `json:"draft"`                // the app is still a draft
	Submitted  bool     `json:"submitted"`            // this run submitted it for publication
	Missing    []string `json:"missing_fields,omitempty"`
}

// Publish uploads a package for an app and brings the app's listing in line
// with the options: it finds or creates the app, accepts the developer
// agreement, uploads the package and waits for its validation, sets the
// listing and release details and, for a draft, submits it for publication.
//
// A draft holds a single release, so the one it has is replaced. The result
// is returned along with the error whenever the run got as far as an app.
func (c *Client) Publish(ctx context.Context, o PublishOptions) (*PublishResult, error) {
	logf := o.Logf
	if logf == nil {
		logf = func(string, ...any) {}
	}
	if err := knownFields("app", "update", o.Listing); err != nil {
		return nil, err
	}
	if err := knownFields("release", "update", o.Release); err != nil {
		return nil, fmt.Errorf("release: %w", err)
	}
	if o.App == "" && o.Name == "" {
		return nil, errors.New("no app to publish to: give its ID or its name")
	}

	result := &PublishResult{}
	if err := c.resolveApp(ctx, o, result, logf); err != nil {
		return nil, err
	}

	if o.AcceptAgreement {
		version, accepted, err := c.AcceptAgreement(ctx, result.App)
		if err != nil {
			return result, err
		}
		if accepted {
			logf("Accepted the Splunk Developer Agreement %s for app %s", version, result.App)
		}
	}

	if result.Draft {
		if err := c.clearDraftReleases(ctx, result.App, logf); err != nil {
			return result, err
		}
	}

	packageID, err := c.UploadPackage(ctx, result.App, o.Package)
	if err != nil {
		return result, err
	}
	result.Package = packageID
	logf("Uploaded package %s, waiting for its validation", packageID)
	validation, err := c.WaitForValidation(ctx, packageID)
	if err != nil {
		return result, err
	}
	result.Validation, result.Failures = validation.Result, validation.Failures
	if !validation.Passed() {
		return result, fmt.Errorf("the package failed validation: %s", strings.Join(validation.Failures, "; "))
	}

	var pkg struct {
		Release json.Number `json:"release_id"`
	}
	if err := c.callJSON(ctx, "package", "get", Request{PathArgs: []string{result.App, packageID}}, &pkg); err != nil {
		return result, fmt.Errorf("reading the uploaded package: %w", err)
	}
	result.Release = pkg.Release.String()
	logf("The package passed validation and is release %s", result.Release)

	listing := maps.Clone(o.Listing)
	if o.App != "" && o.Name != "" { // an app found by its name already has it
		if listing == nil {
			listing = map[string]any{}
		}
		listing["name"] = o.Name
	}
	if len(listing) > 0 {
		if err := c.callJSON(ctx, "app", "update", Request{PathArgs: []string{result.App}, Body: listing}, nil); err != nil {
			return result, fmt.Errorf("setting the listing details: %w", err)
		}
		logf("Set the listing details: %s", strings.Join(slices.Sorted(maps.Keys(listing)), ", "))
	}
	if len(o.Release) > 0 {
		if result.Release == "" {
			return result, errors.New("the package became no release, so its release details cannot be set")
		}
		if err := c.callJSON(ctx, "release", "update", Request{PathArgs: []string{result.App, result.Release}, Body: o.Release}, nil); err != nil {
			return result, fmt.Errorf("setting the release details: %w", err)
		}
		logf("Set the release details: %s", strings.Join(slices.Sorted(maps.Keys(o.Release)), ", "))
	}

	if !result.Draft {
		return result, nil
	}
	var required struct {
		Missing []string `json:"missing_fields"`
	}
	if err := c.callJSON(ctx, "app", "required-fields", Request{PathArgs: []string{result.App}}, &required); err != nil {
		return result, fmt.Errorf("checking what the draft still needs: %w", err)
	}
	if len(required.Missing) > 0 {
		result.Missing = required.Missing
	}
	if !o.Submit {
		return result, nil
	}
	if len(required.Missing) > 0 {
		return result, fmt.Errorf("the draft cannot be submitted yet, it still needs: %s", strings.Join(required.Missing, ", "))
	}
	if err := c.callJSON(ctx, "app", "submit", Request{PathArgs: []string{result.App}}, nil); err != nil {
		return result, fmt.Errorf("submitting the app: %w", err)
	}
	result.Draft, result.Submitted = false, true
	logf("Submitted app %s for publication", result.App)
	return result, nil
}

// resolveApp finds the app to publish to, creating a draft if the account has
// no app of the given name, and records its ID and whether it is a draft.
func (c *Client) resolveApp(ctx context.Context, o PublishOptions, result *PublishResult, logf func(string, ...any)) error {
	type app struct {
		ID   json.Number `json:"id"`
		Name string      `json:"name"`
	}
	var account struct {
		Apps   []app `json:"apps"`
		Drafts []app `json:"apps_drafts"`
	}
	if err := c.callJSON(ctx, "", "whoami", Request{}, &account); err != nil {
		return fmt.Errorf("reading the account: %w", err)
	}

	switch {
	case o.App != "":
		var found app
		if err := c.callJSON(ctx, "app", "get", Request{PathArgs: []string{o.App}}, &found); err != nil {
			return fmt.Errorf("app %s: %w", o.App, err)
		}
		result.App = found.ID.String()
	default:
		named := slices.IndexFunc(account.Apps, func(a app) bool { return a.Name == o.Name })
		if named >= 0 {
			result.App = account.Apps[named].ID.String()
			logf("Publishing to app %s, %q", result.App, o.Name)
			break
		}
		var created app
		err := c.callJSON(ctx, "app", "create", Request{Body: map[string]any{"draft": true, "name": o.Name}}, &created)
		if err != nil {
			return fmt.Errorf("creating the app %q: %w", o.Name, err)
		}
		result.App, result.Created, result.Draft = created.ID.String(), true, true
		logf("Created the draft app %s, %q", result.App, o.Name)
	}
	if result.App == "" {
		return errors.New("the reply of Splunkbase does not say which app this is")
	}
	if slices.ContainsFunc(account.Drafts, func(a app) bool { return a.ID.String() == result.App }) {
		result.Draft = true
	}
	return nil
}

// clearDraftReleases deletes the releases of a draft, which holds one at
// most: Splunkbase refuses a second package otherwise.
func (c *Client) clearDraftReleases(ctx context.Context, appID string, logf func(string, ...any)) error {
	var releases struct {
		Results []struct {
			ID   json.Number `json:"release_id"`
			Name string      `json:"release_name"`
		} `json:"results"`
	}
	if err := c.callJSON(ctx, "release", "list", Request{PathArgs: []string{appID}}, &releases); err != nil {
		return fmt.Errorf("listing the draft's releases: %w", err)
	}
	for _, release := range releases.Results {
		err := c.callJSON(ctx, "release", "delete", Request{PathArgs: []string{appID, release.ID.String()}}, nil)
		if err != nil {
			return fmt.Errorf("replacing release %s of the draft: %w", release.Name, err)
		}
		logf("Removed release %s of the draft, to replace it", release.Name)
	}
	return nil
}

// callJSON calls a catalogue endpoint and decodes its JSON reply into out,
// which may be nil when the reply does not matter.
func (c *Client) callJSON(ctx context.Context, group, name string, in Request, out any) error {
	ep, ok := Lookup(group, name)
	if !ok {
		return fmt.Errorf("the %s endpoint is not in the catalogue", strings.TrimSpace(group+" "+name))
	}
	resp, err := c.Call(ctx, ep, in)
	if err != nil {
		return err
	}
	if out == nil || len(resp.Body) == 0 {
		return nil
	}
	if err := json.Unmarshal(resp.Body, out); err != nil {
		return fmt.Errorf("unexpected reply %.200q", resp.Body)
	}
	return nil
}

// knownFields checks that every field is one the endpoint takes, so that a
// misspelt one is reported instead of being ignored by the API.
func knownFields(group, name string, fields map[string]any) error {
	ep, ok := Lookup(group, name)
	if !ok {
		return fmt.Errorf("the %s %s endpoint is not in the catalogue", group, name)
	}
	var known []string
	for _, p := range ep.Body {
		known = append(known, p.Name)
	}
	for _, field := range slices.Sorted(maps.Keys(fields)) {
		if !slices.Contains(known, field) {
			return fmt.Errorf("unknown field %q; the fields are: %s", field, strings.Join(known, ", "))
		}
	}
	return nil
}
