## spli splunkbase

Search, edit and publish apps on Splunkbase

### Synopsis

Search, edit and publish apps on Splunkbase through its v2 REST API. There is
one command per endpoint of the API, plus "search" and "upload", which combine
several.

What anyone can see needs no account. For the rest, the splunk.com account is
taken from the environment variables SPLUNKBASE_USERNAME and
SPLUNKBASE_PASSWORD, else from the config file, where "spli splunkbase setup"
stores it. The session a login opens is kept between commands, for about twelve
hours, in ~/.spli/splunkbase-session.json; "spli splunkbase logout" forgets it.

### Examples

```
  spli splunkbase search aws
  spli splunkbase info Splunk_TA_windows
  spli splunkbase app create --draft --name "My App" --jsonpath id
  spli splunkbase upload 1234 my_app-1.0.0.tgz
  spli splunkbase release download my_app 1.0.0
```

### Options

```
  -h, --help[=true|false]   Show help for splunkbase
```

### SEE ALSO

* [spli](spli.md)	 - Command-line tool for Splunk, Splunkbase and AppInspect
* [spli splunkbase agreement](spli_splunkbase_agreement.md)	 - Read and accept the Splunk Developer Agreement
* [spli splunkbase app](spli_splunkbase_app.md)	 - Create, edit and publish apps
* [spli splunkbase categories](spli_splunkbase_categories.md)	 - List the app categories
* [spli splunkbase cim-versions](spli_splunkbase_cim-versions.md)	 - List the CIM versions
* [spli splunkbase filters](spli_splunkbase_filters.md)	 - List the filters of the app search
* [spli splunkbase icon](spli_splunkbase_icon.md)	 - Upload or remove an app's icon
* [spli splunkbase info](spli_splunkbase_info.md)	 - Show an app
* [spli splunkbase invitation](spli_splunkbase_invitation.md)	 - Invite users to an app and answer invitations
* [spli splunkbase licenses](spli_splunkbase_licenses.md)	 - List the licenses an app can use
* [spli splunkbase logout](spli_splunkbase_logout.md)	 - Forget the stored Splunkbase session
* [spli splunkbase owner-transfer](spli_splunkbase_owner-transfer.md)	 - Answer requests to take over an app
* [spli splunkbase package](spli_splunkbase_package.md)	 - Inspect the packages uploaded for an app
* [spli splunkbase presigned-url](spli_splunkbase_presigned-url.md)	 - Get a one-time form for sending a package to storage
* [spli splunkbase product-versions](spli_splunkbase_product-versions.md)	 - List the Splunk product versions
* [spli splunkbase publish](spli_splunkbase_publish.md)	 - Upload a package and bring the app's listing up to date
* [spli splunkbase release](spli_splunkbase_release.md)	 - List, edit and download the releases of an app
* [spli splunkbase screenshot](spli_splunkbase_screenshot.md)	 - Manage the screenshots of an app
* [spli splunkbase search](spli_splunkbase_search.md)	 - Search Splunkbase apps by name or description
* [spli splunkbase setup](spli_splunkbase_setup.md)	 - Store the splunk.com account used for Splunkbase and AppInspect
* [spli splunkbase upload](spli_splunkbase_upload.md)	 - Upload a package for an app and wait for its validation
* [spli splunkbase whoami](spli_splunkbase_whoami.md)	 - Show the account you are signed in with

