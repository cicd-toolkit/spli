package splunkbase

// metadataEndpoints mirrors the App Metadata: icons, screenshots, leads and statistics.
var metadataEndpoints = []Endpoint{
	{
		Group: "icon", Name: "upload",
		Method: "POST", Path: "/apps/{app_id}/icon/", Auth: true,
		Summary:     "Upload an app's icon",
		Description: "Upload a PNG image as the app's icon, replacing the one taken from its package. The icon's URL is printed.",
		Encoding:    Multipart,
		Body: []Param{
			{Name: "file", Type: File, Required: true, Help: "The app icon as a PNG image"},
		},
	},
	{
		Group: "icon", Name: "delete",
		Method: "DELETE", Path: "/apps/{app_id}/icon/", Auth: true,
		Summary:     "Remove an app's icon",
		Description: "Remove an app's icon without replacing it. By default the icon comes from the app's package.",
	},
	{
		Group: "app", Name: "leads",
		Method: "GET", Path: "/apps/{app_id}/leads/", Auth: true,
		Summary:     "List who downloaded an app",
		Description: "List the leads of an app, the users who downloaded it, as JSON or, with --format csv, as CSV. Only the app's editors can do this.",
		Query: []Param{
			{Name: "end", Type: String, Help: "End date (YYYY-MM-DD)"},
			{Name: "format", Type: String, Help: "Format of the list: json, the default, or csv"},
			{Name: "include_all", Type: Bool, Help: "Include all downloads in the list"},
			{Name: "start", Type: String, Help: "Start date (YYYY-MM-DD)"},
		},
	},
	{
		Group: "app", Name: "required-fields",
		Method: "GET", Path: "/apps/{app_id}/required_fields/", Auth: true,
		Summary:     "List what a draft app needs before it can be submitted",
		Description: "List the fields a draft app must have before it can be submitted, and which of them are still missing. The list depends on the app's state.",
	},
	{
		Group: "screenshot", Name: "list",
		Method: "GET", Path: "/apps/{app_id}/screenshots/", Auth: false,
		Summary:     "List an app's screenshots",
		Description: "List an app's screenshots in the order they are shown.",
	},
	{
		Group: "screenshot", Name: "upload",
		Method: "POST", Path: "/apps/{app_id}/screenshots/", Auth: false,
		Summary:     "Upload a screenshot",
		Description: "Upload an image as a screenshot of the app. An app holds five at most.",
		Encoding:    Multipart,
		Body: []Param{
			{Name: "file", Type: File, Required: true, Help: "Screenshot image"},
		},
	},
	{
		Group: "screenshot", Name: "get",
		Method: "GET", Path: "/apps/{app_id}/screenshots/{screenshot_id}/", Auth: false,
		Summary:     "Show one screenshot",
		Description: "Show one screenshot of an app: its ID and its URL.",
	},
	{
		Group: "screenshot", Name: "replace",
		Method: "PUT", Path: "/apps/{app_id}/screenshots/{screenshot_id}/", Auth: false,
		Summary:     "Move a screenshot, sent as PUT",
		Description: "The same as \"splunkbase screenshot update\", with --order required.",
		Encoding:    Multipart,
		Body: []Param{
			{Name: "order", Type: Int, Required: true, Help: "New zero-based position of the screenshot among the app's screenshots"},
		},
	},
	{
		Group: "screenshot", Name: "update",
		Method: "PATCH", Path: "/apps/{app_id}/screenshots/{screenshot_id}/", Auth: false,
		Summary:     "Move a screenshot",
		Description: "Move a screenshot to the position given in --order, counted from zero, among the app's screenshots.",
		Encoding:    Multipart,
		Body: []Param{
			{Name: "order", Type: Int, Help: "New zero-based position of the screenshot among the app's screenshots"},
		},
	},
	{
		Group: "screenshot", Name: "delete",
		Method: "DELETE", Path: "/apps/{app_id}/screenshots/{screenshot_id}/", Auth: false,
		Summary:     "Delete a screenshot",
		Description: "Delete one screenshot of an app.",
	},
	{
		Group: "app", Name: "stats",
		Method: "GET", Path: "/apps/{app_id}/stats/", Auth: true,
		Summary:     "Show an app's install, download and view statistics",
		Description: "Show an app's statistics over a date range, as the series of one chart: --category says what is counted and how it is split, --chart-type the kind of chart. Only the app's editors can do this.",
		Query: []Param{
			{Name: "category", Type: String, Required: true, Enum: []string{"inst_app_version", "inst_product", "inst_country", "inst_platform", "dl_app_version", "dl_origin", "dl_country", "dp_view"}, Help: "What to count and how to split it: installs (inst_*), downloads (dl_*) or views of the listing page (dp_view)"},
			{Name: "chart_type", Type: String, Required: true, Enum: []string{"bar", "donut"}, Help: "Kind of chart the series is for"},
			{Name: "end_date", Type: String, Required: true, Help: "Last day of the range, as YYYY-MM-DD"},
			{Name: "start_date", Type: String, Required: true, Help: "First day of the range, as YYYY-MM-DD"},
		},
	},
	{
		Group: "app", Name: "namecheck",
		Method: "GET", Path: "/apps/namecheck/", Auth: true,
		Summary:     "Check whether an app name is free",
		Description: "Check whether an app name is still free. Nothing is printed when it is; the command fails when the name is taken.",
		Query: []Param{
			{Name: "name", Type: String, Required: true, Help: "App name to check"},
		},
	},
}
