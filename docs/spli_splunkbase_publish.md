## spli splunkbase publish

Upload a package and bring the app's listing up to date

### Synopsis

Publish an app package in one go, as a file describes it:

  - find the app, or create it as a draft if your account has none of that name
  - accept the current Splunk Developer Agreement for it, in your name
  - upload the package and wait for its validation
  - set the listing and the release details the file gives
  - submit the app for publication, if it is still a draft

The file is YAML. Its keys are the fields of "splunkbase app update", plus
"release" with those of "splunkbase release update":

  name: My App                  # the app of your account with this name
  app_type: addon
  categories: [9]               # IDs, see "splunkbase categories"
  license_name: Apache License Version 2.0
  license_url: https://www.apache.org/licenses/LICENSE-2.0.html
  description: What the app does, in 22 characters or more.
  release:
    release_notes: First release.
    product_versions: ["10.4"]  # see "splunkbase product-versions"

Give "app: <id>" instead of relying on the name to publish to an app you do not
own, or to rename one. A key the API does not know is an error.

A draft holds a single release, so the one it has is replaced. A submitted app
can no longer be deleted, only archived: --submit=false stops before that step
and lists the fields the draft still needs. An app that is already published is
never submitted again; its new package becomes a new release.

What was done is printed as JSON. The command fails if the package is rejected,
or if a draft cannot be submitted because fields are missing.

```
spli splunkbase publish <package> [flags]
```

### Examples

```
  spli splunkbase publish my_app-1.0.0.tgz
  spli splunkbase publish my_app-1.0.0.tgz --file listing.yaml --submit=false
  spli splunkbase publish my_app-1.0.1.tgz --jsonpath release
```

### Options

```
      --accept-agreement[=true|false]   Accept the current Splunk Developer Agreement for the app, unless it is accepted already (default true)
  -f, --file string                     File describing the app's listing and the release (default "splunkbase.yaml")
  -h, --help[=true|false]               Show help for publish
      --jsonpath string                 Part of the output to print, as a gjson path (default "@pretty")
      --submit[=true|false]             Submit the app for publication if it is still a draft (default true)
```

### SEE ALSO

* [spli splunkbase](spli_splunkbase.md)	 - Search, edit and publish apps on Splunkbase

