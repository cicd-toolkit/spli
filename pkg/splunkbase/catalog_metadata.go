package splunkbase

// metadataEndpoints mirrors the App Metadata: icons, screenshots, leads and statistics.
var metadataEndpoints = []Endpoint{
	{
		Group: "icon", Name: "upload",
		Method: "POST", Path: "/apps/{app_id}/icon/", Auth: true,
		Summary:     "Upload an app's icon image, overriding the one extracted from its package during validation (if any)",
		Description: "Upload an app's icon image, overriding the one extracted from its package during validation (if any). Send the PNG as the file form field.",
		Encoding:    Multipart,
		Body: []Param{
			{Name: "file", Type: File, Required: true, Help: "The app icon as a PNG image"},
		},
	},
	{
		Group: "icon", Name: "delete",
		Method: "DELETE", Path: "/apps/{app_id}/icon/", Auth: true,
		Summary:     "Remove an app's icon image",
		Description: "Remove an app's icon image. By default, an app's icon is extracted from its package during validation - this removes it without replacing it.",
	},
	{
		Group: "app", Name: "leads",
		Method: "GET", Path: "/apps/{app_id}/leads/", Auth: true,
		Summary:     "Download leads for an app's detail page, as JSON or CSV",
		Description: "Download leads for an app's detail page, as JSON or CSV. Restricted to app editors.",
		Query: []Param{
			{Name: "end", Type: String, Help: "End date (YYYY-MM-DD)"},
			{Name: "format", Type: String, Help: "Response format"},
			{Name: "include_all", Type: Bool, Help: "Include all downloads"},
			{Name: "start", Type: String, Help: "Start date (YYYY-MM-DD)"},
		},
	},
	{
		Group: "app", Name: "required-fields",
		Method: "GET", Path: "/apps/{app_id}/required_fields/", Auth: true,
		Summary:     "Get which fields must be filled in before a draft app can be submitted for publication",
		Description: "Get which fields must be filled in before a draft app can be submitted for publication. Required fields change based on the app's current state.",
	},
	{
		Group: "screenshot", Name: "list",
		Method: "GET", Path: "/apps/{app_id}/screenshots/", Auth: false,
		Summary: "List an app's screenshots, in display order",
	},
	{
		Group: "screenshot", Name: "upload",
		Method: "POST", Path: "/apps/{app_id}/screenshots/", Auth: false,
		Summary:  "Upload a screenshot for an app, up to 5 per app",
		Encoding: Multipart,
		Body: []Param{
			{Name: "file", Type: File, Required: true, Help: "Screenshot image"},
		},
	},
	{
		Group: "screenshot", Name: "get",
		Method: "GET", Path: "/apps/{app_id}/screenshots/{screenshot_id}/", Auth: false,
		Summary: "Get a single screenshot for an app",
	},
	{
		Group: "screenshot", Name: "replace",
		Method: "PUT", Path: "/apps/{app_id}/screenshots/{screenshot_id}/", Auth: false,
		Summary:  "Set a screenshot's display order among an app's screenshots",
		Encoding: Multipart,
		Body: []Param{
			{Name: "order", Type: Int, Required: true, Help: "New zero-based position of the screenshot among the app's screenshots"},
		},
	},
	{
		Group: "screenshot", Name: "update",
		Method: "PATCH", Path: "/apps/{app_id}/screenshots/{screenshot_id}/", Auth: false,
		Summary:  "Set a screenshot's display order among an app's screenshots",
		Encoding: Multipart,
		Body: []Param{
			{Name: "order", Type: Int, Help: "New zero-based position of the screenshot among the app's screenshots"},
		},
	},
	{
		Group: "screenshot", Name: "delete",
		Method: "DELETE", Path: "/apps/{app_id}/screenshots/{screenshot_id}/", Auth: false,
		Summary: "Delete a screenshot",
	},
	{
		Group: "app", Name: "stats",
		Method: "GET", Path: "/apps/{app_id}/stats/", Auth: true,
		Summary:     "Get download/usage statistics for an app, aggregated by category and chart type over a date range",
		Description: "Get download/usage statistics for an app, aggregated by category and chart type over a date range. Restricted to app editors.",
		Query: []Param{
			{Name: "category", Type: String, Required: true, Enum: []string{"inst_app_version", "inst_product", "inst_country", "inst_platform", "dl_app_version", "dl_origin", "dl_country", "dp_view"}},
			{Name: "chart_type", Type: String, Required: true, Enum: []string{"bar", "donut"}},
			{Name: "end_date", Type: String, Required: true},
			{Name: "start_date", Type: String, Required: true},
		},
	},
	{
		Group: "app", Name: "namecheck",
		Method: "GET", Path: "/apps/namecheck/", Auth: true,
		Summary: "Check whether an app name is available (not already taken)",
		Query: []Param{
			{Name: "name", Type: String, Required: true, Help: "App name to check"},
		},
	},
}
