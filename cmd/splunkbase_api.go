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

// sbGroup returns the command for a group such as "app owner", creating it
// and its parents on first use.
func sbGroup(groups map[string]*cobra.Command, group string) *cobra.Command {
	if cmd, ok := groups[group]; ok {
		return cmd
	}
	parentGroup, name := "", group
	if i := strings.LastIndex(group, " "); i >= 0 {
		parentGroup, name = group[:i], group[i+1:]
	}
	cmd := &cobra.Command{
		Use:   name,
		Short: fmt.Sprintf("Splunkbase %s API", group),
	}
	sbGroup(groups, parentGroup).AddCommand(cmd)
	groups[group] = cmd
	return cmd
}

// newSBEndpointCmd builds the command for one endpoint: path parameters are
// positional arguments, query parameters and body fields are flags.
func newSBEndpointCmd(ep splunkbase.Endpoint, name string) *cobra.Command {
	pathParams := ep.PathParams()
	use := name
	for _, p := range pathParams {
		use += " <" + p + ">"
	}
	isDownload := ep.Group == "release" && ep.Name == "download"

	var data, output string
	cmd := &cobra.Command{
		Use:   use,
		Short: ep.Summary,
		Long:  fmt.Sprintf("%s\n\n%s /api/v2%s", cmp.Or(ep.Description, ep.Summary+"."), ep.Method, ep.Path),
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

			client, loggedIn, err := newSplunkbaseClient(cmd, ep.Auth)
			if err != nil {
				return err
			}

			if isDownload {
				path, err := client.Download(cmd.Context(), req, output)
				if err != nil {
					return sbHint(err, loggedIn)
				}
				fmt.Fprintln(cmd.OutOrStdout(), path)
				return nil
			}

			resp, err := client.Call(cmd.Context(), ep, req)
			if err != nil {
				return sbHint(err, loggedIn)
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
		cmd.Flags().StringVar(&data, "data", "", "Body fields as a JSON object, or @file to read it from a file; flags override it")
	}
	if isDownload {
		cmd.Flags().StringVarP(&output, "output", "o", "", "File to write the package to (default: its published file name)")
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

// newSplunkbaseClient returns a client for the configured Splunkbase account.
// With login set it opens a session when credentials are configured;
// otherwise the calls are anonymous. The bool reports whether the client
// carries a session.
func newSplunkbaseClient(cmd *cobra.Command, login bool) (*splunkbase.Client, bool, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, false, err
	}

	var opts []splunkbase.Option
	if baseURL := cfg.Get(splunkbaseProfile, "splunkbase_url"); baseURL != "" {
		opts = append(opts, splunkbase.WithBaseURL(baseURL))
	}
	cookie := cfg.Get(splunkbaseProfile, "splunkbase_cookie")
	if cookie != "" {
		opts = append(opts, splunkbase.WithCookie(cookie))
	}
	client := splunkbase.New(opts...)

	username := cfg.Get(splunkbaseProfile, "splunkbase_username")
	password := cfg.Get(splunkbaseProfile, "splunkbase_password")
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
		return fmt.Errorf("%w\nthis call was made anonymously; run `spli splunkbase setup` if it needs your Splunkbase account", err)
	}
	if !apiErr.Unauthenticated() {
		return err
	}
	if loggedIn {
		return fmt.Errorf("%w\nthe session was not accepted; set splunkbase_cookie in ~/.spli/config (or SPLUNK_SPLUNKBASE_COOKIE) to the Cookie header of a signed-in browser session", err)
	}
	return fmt.Errorf("%w\nthis call needs a Splunkbase account; run `spli splunkbase setup` to store your credentials", err)
}
