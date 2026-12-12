package cmd

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"os"
	"strings"

	"github.com/cicd-toolkit/spli/pkg/config"
	"github.com/cicd-toolkit/spli/pkg/splunkbase"
	"github.com/spf13/cobra"
)

// addSplunkbaseAPICommands adds one command per Splunkbase API endpoint to
// parent, grouped as the endpoint catalogue groups them.
func addSplunkbaseAPICommands(parent *cobra.Command) {
	groups := map[string]*cobra.Command{"": parent}
	for _, ep := range splunkbase.Endpoints() {
		sbGroup(groups, ep.Group).AddCommand(newSBEndpointCmd(ep, ep.Name))
	}

	// `splunkbase info <app>` predates the API commands; keep it as a shortcut.
	if ep, ok := splunkbase.Lookup("app", "get"); ok {
		parent.AddCommand(newSBEndpointCmd(ep, "info"))
	}
}

// sbGroupShort describes the commands that group the endpoints.
var sbGroupShort = map[string]string{
	"agreement":      "Read and accept the Splunk Developer Agreement",
	"app":            "Create, edit and publish apps",
	"app owner":      "Offer an app to a new owner",
	"app ownership":  "Show and change who an app is attributed to",
	"app rating":     "Show and set your rating of an app",
	"icon":           "Upload or remove an app's icon",
	"invitation":     "Invite users to an app and answer invitations",
	"owner-transfer": "Answer requests to take over an app",
	"package":        "Inspect the packages uploaded for an app",
	"release":        "List, edit and download the releases of an app",
	"screenshot":     "Manage the screenshots of an app",
}

// sbGroup returns the command for a group such as "app owner", creating it
// and its parents on first use.
func sbGroup(groups map[string]*cobra.Command, group string) *cobra.Command {
	if cmd, ok := groups[group]; ok {
		return cmd
	}
	parentGroup, name := "", group
	if parent, last, ok := strings.CutLast(group, " "); ok {
		parentGroup, name = parent, last
	}
	cmd := &cobra.Command{
		Use:   name,
		Short: sbGroupShort[group],
	}
	sbGroup(groups, parentGroup).AddCommand(cmd)
	groups[group] = cmd
	return cmd
}

// newSBEndpointCmd builds the command for one endpoint: path parameters are
// positional arguments, query parameters and body fields are flags.
func newSBEndpointCmd(ep splunkbase.Endpoint, name string) *cobra.Command {
	pathParams := ep.PathParams()
	var use strings.Builder
	use.WriteString(name)
	for _, p := range pathParams {
		use.WriteString(" <" + p + ">")
	}
	isDownload := ep.Group == "release" && ep.Name == "download"
	// Splunkbase refuses to publish an app whose owner has not accepted the
	// Splunk Developer Agreement, so submitting accepts it first.
	isSubmit := ep.Group == "app" && ep.Name == "submit"

	description := cmp.Or(ep.Description, ep.Summary+".")
	if isSubmit {
		description += "\n\nThe current Splunk Developer Agreement is accepted for the app first, in your name, unless the app accepted it already; --accept-agreement=false leaves it unaccepted."
	}

	var data, output string
	var acceptAgreement bool
	cmd := &cobra.Command{
		Use:   use.String(),
		Short: ep.Summary,
		Long:  fmt.Sprintf("%s\n\n%s /api/v2%s", description, ep.Method, ep.Path),
		Args:  cobra.ExactArgs(len(pathParams)),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := splunkbase.Request{PathArgs: args}
			var err error
			if req.Query, err = sbFlagValues(cmd, ep.Query); err != nil {
				return err
			}
			if req.Body, err = sbBody(cmd, ep, data); err != nil {
				return err
			}

			if isDownload {
				var path string
				err := sbCall(cmd, ep.Auth, func(client *splunkbase.Client) (err error) {
					path, err = client.Download(cmd.Context(), req, output)
					return err
				})
				if err != nil {
					return err
				}
				_, err = fmt.Fprintln(cmd.OutOrStdout(), path)
				return err
			}

			var resp *splunkbase.Response
			err = sbCall(cmd, ep.Auth, func(client *splunkbase.Client) (err error) {
				if isSubmit && acceptAgreement {
					if err := sbAcceptAgreement(cmd, client, args[0]); err != nil {
						return err
					}
				}
				resp, err = client.Call(cmd.Context(), ep, req)
				return err
			})
			if err != nil {
				return err
			}
			switch {
			case len(resp.Body) == 0:
				return nil
			case resp.IsJSON():
				return printJSON(cmd, resp.Body)
			default:
				_, err = fmt.Fprint(cmd.OutOrStdout(), string(resp.Body))
				return err
			}
		},
	}

	sbAddFlags(cmd, ep.Query)
	sbAddFlags(cmd, ep.Body)
	for _, p := range ep.Query {
		if p.Required {
			_ = cmd.MarkFlagRequired(sbFlagName(p))
		}
	}
	if ep.Encoding == splunkbase.JSONBody || ep.Encoding == splunkbase.Multipart {
		cmd.Flags().StringVar(&data, "data", "", "Body fields as a JSON object, or @file to read them from a file; flags override them")
	}
	if isSubmit {
		cmd.Flags().BoolVar(&acceptAgreement, "accept-agreement", true, acceptAgreementHelp)
	}
	if isDownload {
		cmd.Flags().StringVarP(&output, "output", "o", "", "File to write the package to (default: its published file name)")
		_ = cmd.MarkFlagFilename("output")
	} else {
		addJSONPath(cmd, "@pretty")
	}
	return cmd
}

// sbFlagName is the flag for a parameter: "CIM_versions" becomes "cim-versions".
func sbFlagName(p splunkbase.Param) string {
	return strings.ToLower(strings.ReplaceAll(p.Name, "_", "-"))
}

func sbAddFlags(cmd *cobra.Command, params []splunkbase.Param) {
	flags := cmd.Flags()
	for _, p := range params {
		name, help := sbFlagName(p), p.Help
		if len(p.Enum) > 0 && len(p.Enum) <= 8 {
			help = strings.TrimSpace(help + " (" + strings.Join(p.Enum, ", ") + ")")
		}
		if p.Required {
			help = strings.TrimSpace(help + " (required)")
		}
		switch p.Type {
		case splunkbase.Int:
			flags.Int(name, 0, help)
		case splunkbase.Bool:
			flags.Bool(name, false, help)
		case splunkbase.Strings:
			flags.StringSlice(name, nil, help)
		case splunkbase.Ints:
			flags.IntSlice(name, nil, help)
		case splunkbase.File:
			flags.String(name, "", strings.TrimSpace(help+" (path of the file to upload)"))
		case splunkbase.JSON:
			flags.String(name, "", strings.TrimSpace(help+" (JSON)"))
		default:
			flags.String(name, "", help)
		}

		switch {
		case p.Type == splunkbase.File:
			_ = cmd.MarkFlagFilename(name)
		case len(p.Enum) > 0:
			completeFlagChoices(cmd, name, p.Enum...)
		}
	}
}

// sbFlagValues returns the value of every parameter whose flag was set,
// keyed by the parameter's name on the wire.
func sbFlagValues(cmd *cobra.Command, params []splunkbase.Param) (map[string]any, error) {
	flags := cmd.Flags()
	values := map[string]any{}
	for _, p := range params {
		name := sbFlagName(p)
		if !flags.Changed(name) {
			continue
		}
		var value any
		var err error
		switch p.Type {
		case splunkbase.Int:
			value, err = flags.GetInt(name)
		case splunkbase.Bool:
			value, err = flags.GetBool(name)
		case splunkbase.Strings:
			value, err = flags.GetStringSlice(name)
		case splunkbase.Ints:
			value, err = flags.GetIntSlice(name)
		case splunkbase.JSON:
			var raw string
			raw, err = flags.GetString(name)
			if err == nil && !json.Valid([]byte(raw)) {
				err = fmt.Errorf("--%s is not valid JSON", name)
			}
			value = json.RawMessage(raw)
		default:
			value, err = flags.GetString(name)
		}
		if err != nil {
			return nil, err
		}
		values[p.Name] = value
	}
	return values, nil
}

// sbBody merges the --data object with the body flags; flags win. A required
// field may come from either, so it is checked here rather than by cobra.
func sbBody(cmd *cobra.Command, ep splunkbase.Endpoint, data string) (map[string]any, error) {
	body := map[string]any{}
	if data != "" {
		raw := []byte(data)
		if path, ok := strings.CutPrefix(data, "@"); ok {
			var err error
			if raw, err = os.ReadFile(path); err != nil {
				return nil, fmt.Errorf("--data: %w", err)
			}
		}
		if err := json.Unmarshal(raw, &body); err != nil {
			return nil, fmt.Errorf("--data must be a JSON object: %w", err)
		}
		if body == nil { // JSON null
			return nil, fmt.Errorf("--data must be a JSON object, got null")
		}
	}
	fields, err := sbFlagValues(cmd, ep.Body)
	if err != nil {
		return nil, err
	}
	maps.Copy(body, fields)

	var missing []string
	for _, p := range ep.Body {
		if _, ok := body[p.Name]; p.Required && !ok {
			missing = append(missing, `"`+sbFlagName(p)+`"`)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("required flag(s) %s not set", strings.Join(missing, ", "))
	}
	return body, nil
}

// sbCall runs call with a client for the configured Splunkbase account and
// explains an error the API returned for lack of a session.
//
// With auth set the client logs in first. Otherwise the call is made
// anonymously, and repeated after logging in if the API then asks for a
// session: endpoints documented as public still do for unpublished apps.
func sbCall(cmd *cobra.Command, auth bool, call func(*splunkbase.Client) error) error {
	client, loggedIn, err := newSplunkbaseClient(cmd, auth)
	if err != nil {
		return err
	}
	err = call(client)
	if apiErr, ok := errors.AsType[*splunkbase.APIError](err); ok && apiErr.Unauthenticated() && !auth && !loggedIn {
		if client, loggedIn, err = newSplunkbaseClient(cmd, true); err != nil {
			return err
		}
		if loggedIn {
			err = call(client)
		} else {
			err = apiErr
		}
	}
	return sbHint(err, loggedIn)
}

// newSplunkbaseClient returns a client for the configured Splunkbase account.
// With login set it opens a session when credentials are configured, in the
// environment or the config file; otherwise the calls are anonymous. The bool
// reports whether the client carries a session.
func newSplunkbaseClient(cmd *cobra.Command, login bool) (*splunkbase.Client, bool, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, false, err
	}

	var opts []splunkbase.Option
	if baseURL := splunkbaseSetting(cfg, "url"); baseURL != "" {
		opts = append(opts, splunkbase.WithBaseURL(baseURL))
	}
	cookie := splunkbaseSetting(cfg, "cookie")
	if cookie != "" {
		opts = append(opts, splunkbase.WithCookie(cookie))
	}
	client := splunkbase.New(opts...)

	username := splunkbaseSetting(cfg, "username")
	password := splunkbaseSetting(cfg, "password")
	if !login || cookie != "" || username == "" || password == "" {
		return client, cookie != "", nil
	}
	if err := client.Login(cmd.Context(), username, password); err != nil {
		return nil, false, err
	}
	return client, true, nil
}

// sbHint adds what to do next to an error the API returned for lack of a session.
func sbHint(err error, loggedIn bool) error {
	apiErr, ok := errors.AsType[*splunkbase.APIError](err)
	if !ok {
		return err
	}
	if !loggedIn && apiErr.StatusCode == http.StatusForbidden && !apiErr.Unauthenticated() {
		return fmt.Errorf("%w\nthis call was made anonymously; set SPLUNKBASE_USERNAME and SPLUNKBASE_PASSWORD or run `spli splunkbase setup` if it needs your Splunkbase account", err)
	}
	if !apiErr.Unauthenticated() {
		return err
	}
	if loggedIn {
		return fmt.Errorf("%w\nthe session was not accepted; set SPLUNKBASE_COOKIE (or splunkbase_cookie in ~/.spli/config) to the Cookie header of a signed-in browser session", err)
	}
	return fmt.Errorf("%w\nthis call needs a Splunkbase account; set SPLUNKBASE_USERNAME and SPLUNKBASE_PASSWORD or run `spli splunkbase setup`", err)
}
