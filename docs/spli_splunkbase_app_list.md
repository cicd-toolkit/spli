## spli splunkbase app list

Search and list publicly discoverable apps (public and approved) matching the given filters

### Synopsis

Search and list publicly discoverable apps (public and approved) matching the given filters. Publicly accessible; private, unapproved, and draft apps are never returned here regardless of authentication.

GET /api/v2/apps/

```
spli splunkbase app list [flags]
```

### Options

```
      --agents string                        Filter for apps whose latest release uses the Splunk AI library (false, true)
      --ai-content strings                   Filter for apps whose latest release has the selected AI content features (agents, mcp_tools)
      --app-type string                      Filter by app, add-on, or connector
      --appid string                         Filter by the app's stable package identifier
      --archive string                       Include archived apps, exclude them, or include both archived and active apps (all, false, true)
      --archived-since string                Filter for apps archived on or after this date
      --author string                        Filter by the author shown for the app: the partner name, splunk, cisco, or the developer's username
      --built-by strings                     Filter by the organization or type of publisher
      --categories strings                   Filter by one or more app categories
      --cim-versions strings                 Filter by CIM versions supported by the latest release
      --cloud-compatible string              Filter by whether the latest release is compatible with Splunk Cloud (false, true)
      --content strings                      Filter by content types included in the latest release
      --fips-compatibility string            Filter by whether the latest release is FIPS compatible (false, true)
  -h, --help[=true|false]                    help for list
      --highly-rated string                  Filter by whether the app's average rating is at least four stars (false, true)
      --ids ints                             Filter by one or more numeric Splunkbase app IDs
      --include strings                      Comma-separated list of optional fields to include in the response
      --install-method-distributed strings   Filter by Cloud compatibility for the Classic architecture
      --instance-type string                 Filters release-related query parameters (version_compatibility, platform, etc.) against the cloud default release instead of the enterprise default release (cloud)
      --jsonpath string                      gjson path selecting what to print (default "@pretty")
      --limit int                            Number of results to return per page
      --mcp-tools string                     Filter for apps whose latest release has MCP tools enabled (false, true)
      --order string                         Sort apps by release date, relevance, popularity, or install method (install_method_distributed, install_method_single, latest, popular, relevance)
      --page int                             A page number within the paginated result set
      --partner string                       Filter by the partner publisher name
      --platform strings                     Filter by the platform supported by the latest release
      --product strings                      Filter by one or more Splunk products
      --product-types string                 Filter by one or more product types supported by the app
      --published-since string               Filter for apps first published on or after this date
      --query string                         Search app names and descriptions for matching terms
      --reinstated-since string              Filter for apps reinstated on or after this date
      --sourcetypes strings                  Filter by sourcetypes associated with the latest release
      --spl-compatibility strings            Filter by the SPL language mode supported by the latest release: SPL1 or SPL2
      --support strings                      Filter by the support classification shown for the app
      --tags strings                         Filter by tags associated with the latest release
      --technology strings                   Filter by one or more technologies associated with the app
      --versions string                      Filter by one or more Splunk product versions supported by the latest release
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Splunkbase app API

