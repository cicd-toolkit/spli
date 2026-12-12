## spli splunkbase

Work with Splunkbase

### Synopsis

Search, inspect and publish apps on Splunkbase through its v2 REST API.

Public endpoints need no account. For the others, the splunk.com account is
taken from the environment variables SPLUNKBASE_USERNAME and
SPLUNKBASE_PASSWORD, else from the config file, where "spli splunkbase setup"
stores it.

### Options

```
  -h, --help[=true|false]   help for splunkbase
```

### SEE ALSO

* [spli](spli.md)	 - splunk cli
* [spli splunkbase agreement](spli_splunkbase_agreement.md)	 - Splunkbase agreement API
* [spli splunkbase app](spli_splunkbase_app.md)	 - Splunkbase app API
* [spli splunkbase categories](spli_splunkbase_categories.md)	 - List app categories available for browsing and filtering apps
* [spli splunkbase cim-versions](spli_splunkbase_cim-versions.md)	 - List publicly available Common Information Model (CIM) versions
* [spli splunkbase filters](spli_splunkbase_filters.md)	 - List the platforms, products, versions, and categories available for browsing and filtering apps
* [spli splunkbase icon](spli_splunkbase_icon.md)	 - Splunkbase icon API
* [spli splunkbase info](spli_splunkbase_info.md)	 - Get app details by app_id (string) or numeric ID
* [spli splunkbase invitation](spli_splunkbase_invitation.md)	 - Splunkbase invitation API
* [spli splunkbase licenses](spli_splunkbase_licenses.md)	 - Return the OSS and third-party licenses applicable to the requesting user
* [spli splunkbase owner-transfer](spli_splunkbase_owner-transfer.md)	 - Splunkbase owner-transfer API
* [spli splunkbase package](spli_splunkbase_package.md)	 - Splunkbase package API
* [spli splunkbase presigned-url](spli_splunkbase_presigned-url.md)	 - Returns a presigned S3 POST URL and required form fields for uploading a release package directly to S3
* [spli splunkbase product-versions](spli_splunkbase_product-versions.md)	 - List product versions available for compatibility filtering, optionally scoped to a single product via the product query parameter (defaults to 'splunk')
* [spli splunkbase release](spli_splunkbase_release.md)	 - Splunkbase release API
* [spli splunkbase screenshot](spli_splunkbase_screenshot.md)	 - Splunkbase screenshot API
* [spli splunkbase search](spli_splunkbase_search.md)	 - Search Splunkbase apps by name or description
* [spli splunkbase setup](spli_splunkbase_setup.md)	 - Store the Splunkbase account
* [spli splunkbase upload](spli_splunkbase_upload.md)	 - Upload a package for an app and wait for its validation
* [spli splunkbase whoami](spli_splunkbase_whoami.md)	 - Get details for the authenticated current user

