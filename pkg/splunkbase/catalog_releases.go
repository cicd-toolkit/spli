package splunkbase

// releaseEndpoints mirrors the Releases: app releases and uploaded packages.
var releaseEndpoints = []Endpoint{
	{
		Group: "package", Name: "list",
		Method: "GET", Path: "/apps/{app_id}/packages/", Auth: true,
		Summary: "List uploaded packages for an app",
		Query: []Param{
			{Name: "limit", Type: Int, Help: "Number of results to return per page"},
			{Name: "page", Type: Int, Help: "A page number within the paginated result set"},
		},
	},
	{
		Group: "package", Name: "get",
		Method: "GET", Path: "/apps/{app_id}/packages/{package_id}/", Auth: true,
		Summary: "Get a single uploaded package for an app",
	},
	{
		Group: "package", Name: "in-progress",
		Method: "GET", Path: "/apps/{app_id}/packages/in_progress/", Auth: true,
		Summary: "Check whether an app has a package validation currently in progress",
	},
	{
		Group: "release", Name: "list",
		Method: "GET", Path: "/apps/{app_id}/releases/", Auth: true,
		Summary: "List releases for an app",
		Query: []Param{
			{Name: "limit", Type: Int, Help: "Number of results to return per page"},
			{Name: "page", Type: Int, Help: "A page number within the paginated result set"},
		},
	},
	{
		Group: "release", Name: "replace",
		Method: "PUT", Path: "/apps/{app_id}/releases/{release_id}/", Auth: true,
		Summary:     "Update a release by SemVer name (e.g. 1.0.0) or numeric ID",
		Description: "Update a release by SemVer name (e.g. 1.0.0) or numeric ID. The parent app can be identified by string or numeric app ID.",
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
		Summary:     "Partially update a release by SemVer name (e.g. 1.0.0) or numeric ID",
		Description: "Partially update a release by SemVer name (e.g. 1.0.0) or numeric ID. The parent app can be identified by string or numeric app ID.",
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
		Description: "Delete a release. The app's default release, or a release that has ever been made public, cannot be deleted.",
	},
	{
		Group: "release", Name: "custom-issues",
		Method: "GET", Path: "/apps/{app_id}/releases/{release_id}/custom_issues/", Auth: true,
		Summary: "Get a release's outstanding custom AppInspect issues that still need to be fixed",
	},
	{
		Group: "release", Name: "download",
		Method: "GET", Path: "/apps/{app_id}/releases/{release_id}/download/", Auth: true,
		Summary:     "Download a package for a given release",
		Description: "Download a package for a given release. The app can be identified by string app_id or numeric ID. The release can be identified by SemVer name (e.g. 1.0.0) or numeric ID. This endpoint will return a 302 redirect to the file's CDN URL if the download is successful.",
		Query: []Param{
			{Name: "lead", Type: String, Enum: []string{"true", "false"}, Help: "Analytics consent"},
		},
	},
	{
		Group: "release", Name: "generated-metadata",
		Method: "GET", Path: "/apps/{app_id}/releases/{release_id}/generated_metadata/", Auth: true,
		Summary:     "Get AI-generated metadata for a release",
		Description: "Get AI-generated metadata for a release. A release that has no analysis returns status UNAVAILABLE with a null result.",
	},
	{
		Group: "release", Name: "report-analysis",
		Method: "GET", Path: "/apps/{app_id}/releases/{release_id}/report_analysis/", Auth: true,
		Summary:     "Get presigned link to AppInspect report analysis for a release valid for 1 hour",
		Description: "Get presigned link to AppInspect report analysis for a release valid for 1 hour. Only available for releases that failed AppInspect validation.",
	},
	{
		Group: "release", Name: "validation-report-html",
		Method: "GET", Path: "/apps/{app_id}/releases/{release_id}/validation_report_html/", Auth: true,
		Summary:     "Get the AppInspect validation report for a release, rendered as HTML",
		Description: "Get the AppInspect validation report for a release, rendered as HTML. Pass download as a query parameter to receive it as a file attachment instead of inline HTML.",
		Query: []Param{
			{Name: "download", Type: String},
		},
	},
	{
		Group: "release", Name: "validation-report",
		Method: "GET", Path: "/apps/{app_id}/releases/{release_id}/validation_report/", Auth: true,
		Summary: "Get the AppInspect validation report for a release, as JSON",
	},
	{
		Group: "release", Name: "validation-status",
		Method: "GET", Path: "/apps/{app_id}/releases/{release_id}/validation_status/", Auth: true,
		Summary: "Get the AppInspect validation status for a release",
	},
}
