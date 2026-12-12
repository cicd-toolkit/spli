## spli splunkbase release custom-issues

Get a release's outstanding custom AppInspect issues that still need to be fixed

### Synopsis

Get a release's outstanding custom AppInspect issues that still need to be fixed.

GET /api/v2/apps/{app_id}/releases/{release_id}/custom_issues/

```
spli splunkbase release custom-issues <app_id> <release_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for custom-issues
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - Splunkbase release API

