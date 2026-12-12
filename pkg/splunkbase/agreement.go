package splunkbase

import (
	"context"
	"encoding/json"
	"fmt"
)

// AcceptAgreement records the app owner's acceptance of the current Splunk
// Developer Agreement for an app, which Splunkbase requires before the app
// can be submitted. It returns the version of that agreement and whether this
// call accepted it: an app that already accepted the version is left alone.
func (c *Client) AcceptAgreement(ctx context.Context, appID string) (version string, accepted bool, err error) {
	current, okCurrent := Lookup("agreement", "get")
	history, okHistory := Lookup("agreement", "list")
	accept, okAccept := Lookup("agreement", "owner-accept")
	if !okCurrent || !okHistory || !okAccept {
		return "", false, fmt.Errorf("the agreement endpoints are not in the catalogue")
	}

	resp, err := c.Call(ctx, current, Request{})
	if err != nil {
		return "", false, fmt.Errorf("reading the Splunk Developer Agreement: %w", err)
	}
	var latest struct {
		Agreement struct {
			ID      json.Number `json:"id"`
			Version string      `json:"version_string"`
		} `json:"agreement"`
	}
	if err := json.Unmarshal(resp.Body, &latest); err != nil || latest.Agreement.ID == "" {
		return "", false, fmt.Errorf("reading the Splunk Developer Agreement: unexpected reply %.200q", resp.Body)
	}
	version = latest.Agreement.Version

	resp, err = c.Call(ctx, history, Request{PathArgs: []string{appID}})
	if err != nil {
		return version, false, fmt.Errorf("reading the agreements app %s accepted: %w", appID, err)
	}
	var acceptances []struct {
		Version string `json:"version_string"`
	}
	_ = json.Unmarshal(resp.Body, &acceptances) // an unreadable history counts as empty
	for _, acceptance := range acceptances {
		if acceptance.Version == version {
			return version, false, nil
		}
	}

	_, err = c.Call(ctx, accept, Request{PathArgs: []string{appID, latest.Agreement.ID.String()}})
	if err != nil {
		return version, false, fmt.Errorf("accepting the Splunk Developer Agreement %s: %w", version, err)
	}
	return version, true, nil
}
