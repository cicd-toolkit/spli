## spli splunkbase release validation-status

Show a release's AppInspect validation status

### Synopsis

Show whether the AppInspect validation of a release succeeded.

GET /api/v2/apps/{app_id}/releases/{release_id}/validation_status/

```
spli splunkbase release validation-status <app_id> <release_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for validation-status
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - List, edit and download the releases of an app

