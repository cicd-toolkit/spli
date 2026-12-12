## spli splunkbase release custom-issues

List a release's open AppInspect issues

### Synopsis

List the custom AppInspect issues of a release that still need fixing.

GET /api/v2/apps/{app_id}/releases/{release_id}/custom_issues/

```
spli splunkbase release custom-issues <app_id> <release_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for custom-issues
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - List, edit and download the releases of an app

