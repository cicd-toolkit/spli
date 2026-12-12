package splunkbase

// referenceEndpoints mirrors the Reference Data: filters, categories, versions and licenses.
var referenceEndpoints = []Endpoint{
	{
		Group: "", Name: "categories",
		Method: "GET", Path: "/categories/", Auth: true,
		Summary:     "List the app categories",
		Description: "List the categories an app can be filed under, with their IDs.",
	},
	{
		Group: "", Name: "cim-versions",
		Method: "GET", Path: "/cim_versions/", Auth: true,
		Summary:     "List the CIM versions",
		Description: "List the versions of the Common Information Model (CIM) that an app can declare.",
	},
	{
		Group: "", Name: "filters",
		Method: "GET", Path: "/filters/", Auth: true,
		Summary:     "List the filters of the app search",
		Description: "List the platforms, products, versions and categories by which apps can be browsed and filtered.",
	},
	{
		Group: "", Name: "licenses",
		Method: "GET", Path: "/licenses/", Auth: true,
		Summary:     "List the licenses an app can use",
		Description: "List the open-source and third-party licenses you can pick for an app. The set depends on your account.",
	},
	{
		Group: "", Name: "product-versions",
		Method: "GET", Path: "/product_versions/", Auth: true,
		Summary:     "List the Splunk product versions",
		Description: "List the versions of a product that an app can declare compatibility with. --product picks the product, splunk by default.",
		Query: []Param{
			{Name: "product", Type: String, Help: "Product name to scope versions to"},
			{Name: "version_string", Type: String, Help: "Filter by exact version string, e.g. '10.6'"},
		},
	},
}
