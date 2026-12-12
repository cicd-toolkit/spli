package splunkbase

// referenceEndpoints mirrors the Reference Data: filters, categories, versions and licenses.
var referenceEndpoints = []Endpoint{
	{
		Group: "", Name: "categories",
		Method: "GET", Path: "/categories/", Auth: true,
		Summary: "List app categories available for browsing and filtering apps",
	},
	{
		Group: "", Name: "cim-versions",
		Method: "GET", Path: "/cim_versions/", Auth: true,
		Summary: "List publicly available Common Information Model (CIM) versions",
	},
	{
		Group: "", Name: "filters",
		Method: "GET", Path: "/filters/", Auth: true,
		Summary: "List the platforms, products, versions, and categories available for browsing and filtering apps",
	},
	{
		Group: "", Name: "licenses",
		Method: "GET", Path: "/licenses/", Auth: true,
		Summary:     "Return the OSS and third-party licenses applicable to the requesting user",
		Description: "Return the OSS and third-party licenses applicable to the requesting user. The specific set of licenses returned depends on the user's account.",
	},
	{
		Group: "", Name: "product-versions",
		Method: "GET", Path: "/product_versions/", Auth: true,
		Summary: "List product versions available for compatibility filtering, optionally scoped to a single product via the product query parameter (defaults to 'splunk')",
		Query: []Param{
			{Name: "product", Type: String, Help: "Product name to scope versions to"},
			{Name: "version_string", Type: String, Help: "Filter by exact version string, e.g. '10.6'"},
		},
	},
}
