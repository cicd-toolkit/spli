## spli splunkbase release validation-report

Show a release's AppInspect report as JSON

### Synopsis

Print the AppInspect validation report of a release as JSON.

GET /api/v2/apps/{app_id}/releases/{release_id}/validation_report/

```
spli splunkbase release validation-report <app_id> <release_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for validation-report
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - List, edit and download the releases of an app

