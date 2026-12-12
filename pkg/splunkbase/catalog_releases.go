package splunkbase

// releaseEndpoints mirrors the Releases: app releases and uploaded packages.
var releaseEndpoints = []Endpoint{
	{
		Group: "package", Name: "list",
		Method: "GET", Path: "/apps/{app_id}/packages/", Auth: true,
		Summary:     "List the packages uploaded for an app",
		Description: "List the packages uploaded for an app, with the outcome of their validation and the release each one became.",
		Query: []Param{
			{Name: "limit", Type: Int, Help: "Number of results to return per page"},
			{Name: "page", Type: Int, Help: "A page number within the paginated result set"},
		},
	},
	{
		Group: "package", Name: "get",
		Method: "GET", Path: "/apps/{app_id}/packages/{package_id}/", Auth: true,
		Summary:     "Show one uploaded package",
		Description: "Show one package uploaded for an app: the outcome of its validation and the release it became.",
	},
	{
		Group: "package", Name: "in-progress",
		Method: "GET", Path: "/apps/{app_id}/packages/in_progress/", Auth: true,
		Summary:     "Show whether a package is being validated",
		Description: "Show whether one of the app's packages is being validated right now.",
	},
	{
		Group: "release", Name: "list",
		Method: "GET", Path: "/apps/{app_id}/releases/", Auth: true,
		Summary:     "List an app's releases",
		Description: "List the releases of an app, with their version, size, checksums and whether they passed validation.",
		Query: []Param{
			{Name: "limit", Type: Int, Help: "Number of results to return per page"},
			{Name: "page", Type: Int, Help: "A page number within the paginated result set"},
		},
	},
	{
		Group: "release", Name: "replace",
		Method: "PUT", Path: "/apps/{app_id}/releases/{release_id}/", Auth: true,
		Summary:     "Set a release's details",
		Description: "Set the details of a release in one call. <release_id> is the release's version, such as 1.0.0, or its number. \"splunkbase release update\" changes some details and leaves the rest.",
		Encoding:    JSONBody,
		Body: []Param{
			{Name: "release_notes", Type: String, Help: "Markdown-formatted release notes provided by the publisher"},
			{Name: "CIM_versions", Type: Strings, Help: "CIM version strings compatible with this release, e.g. [\"4.x\", \"5.x\"]"},
			{Name: "product_versions", Type: Strings, Help: "Product version strings compatible with this release, e.g. [\"9.1\", \"9.2\"]"},
			{Name: "public", Type: Bool, Help: "Whether this release is publicly visible"},
			{Name: "published_datetime", Type: String, Help: "When this release was published"},
			{Name: "platform", Type: String, Enum: []string{"independent", "linux", "windows", "freebsd", "sunos", "aix", "darwin"}, Help: "The operating system platform for this release"},
			{Name: "fips_compatibility", Type: Bool, Help: "Whether this release is compatible with FIPS requirements"},
			{Name: "schedule_release", Type: String, Help: "When this release is scheduled to become public"},
		},
	},
	{
		Group: "release", Name: "update",
		Method: "PATCH", Path: "/apps/{app_id}/releases/{release_id}/", Auth: true,
		Summary:     "Change some of a release's details",
		Description: "Change the details of a release that you name and leave the others as they are. <release_id> is the release's version, such as 1.0.0, or its number.",
		Encoding:    JSONBody,
		Body: []Param{
			{Name: "release_notes", Type: String, Help: "Markdown-formatted release notes provided by the publisher"},
			{Name: "CIM_versions", Type: Strings, Help: "CIM version strings compatible with this release, e.g. [\"4.x\", \"5.x\"]"},
			{Name: "product_versions", Type: Strings, Help: "Product version strings compatible with this release, e.g. [\"9.1\", \"9.2\"]"},
			{Name: "public", Type: Bool, Help: "Whether this release is publicly visible"},
			{Name: "published_datetime", Type: String, Help: "When this release was published"},
			{Name: "platform", Type: String, Enum: []string{"independent", "linux", "windows", "freebsd", "sunos", "aix", "darwin"}, Help: "The operating system platform for this release"},
			{Name: "fips_compatibility", Type: Bool, Help: "Whether this release is compatible with FIPS requirements"},
			{Name: "schedule_release", Type: String, Help: "When this release is scheduled to become public"},
		},
	},
	{
		Group: "release", Name: "delete",
		Method: "DELETE", Path: "/apps/{app_id}/releases/{release_id}/", Auth: true,
		Summary:     "Delete a release",
		Description: "Delete a release. The app's default release, and a release that was ever public, cannot be deleted.",
	},
	{
		Group: "release", Name: "custom-issues",
		Method: "GET", Path: "/apps/{app_id}/releases/{release_id}/custom_issues/", Auth: true,
		Summary:     "List a release's open AppInspect issues",
		Description: "List the custom AppInspect issues of a release that still need fixing.",
	},
	{
		Group: "release", Name: "download",
		Method: "GET", Path: "/apps/{app_id}/releases/{release_id}/download/", Auth: true,
		Summary:     "Download a release's package",
		Description: "Download the package of a release and print the path it was saved to: its published file name in the current directory, or the file named with --output. <release_id> is the release's version, such as 1.0.0, or its number.",
		Query: []Param{
			{Name: "lead", Type: String, Enum: []string{"true", "false"}, Help: "Your analytics consent for this download"},
		},
	},
	{
		Group: "release", Name: "generated-metadata",
		Method: "GET", Path: "/apps/{app_id}/releases/{release_id}/generated_metadata/", Auth: true,
		Summary:     "Show the listing texts generated for a release",
		Description: "Show the texts Splunkbase generated for a release with AI: summary, description, installation and troubleshooting. A release that was not analysed has the status UNAVAILABLE and no result.",
	},
	{
		Group: "release", Name: "report-analysis",
		Method: "GET", Path: "/apps/{app_id}/releases/{release_id}/report_analysis/", Auth: true,
		Summary:     "Get a link to the analysis of a failed release",
		Description: "Get a link, valid for one hour, to the analysis of a release's AppInspect report. Only releases that failed validation have one.",
	},
	{
		Group: "release", Name: "validation-report-html",
		Method: "GET", Path: "/apps/{app_id}/releases/{release_id}/validation_report_html/", Auth: true,
		Summary:     "Show a release's AppInspect report as HTML",
		Description: "Print the AppInspect validation report of a release as an HTML page. Redirect it to a file to open it in a browser.",
		Query: []Param{
			{Name: "download", Type: String, Help: "Set to any value to get the report as a file attachment"},
		},
	},
	{
		Group: "release", Name: "validation-report",
		Method: "GET", Path: "/apps/{app_id}/releases/{release_id}/validation_report/", Auth: true,
		Summary:     "Show a release's AppInspect report as JSON",
		Description: "Print the AppInspect validation report of a release as JSON.",
	},
	{
		Group: "release", Name: "validation-status",
		Method: "GET", Path: "/apps/{app_id}/releases/{release_id}/validation_status/", Auth: true,
		Summary:     "Show a release's AppInspect validation status",
		Description: "Show whether the AppInspect validation of a release succeeded.",
	},
}
