## spli splunkbase release validation-report

Get the AppInspect validation report for a release, as JSON

### Synopsis

Get the AppInspect validation report for a release, as JSON.

GET /api/v2/apps/{app_id}/releases/{release_id}/validation_report/

```
spli splunkbase release validation-report <app_id> <release_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for validation-report
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - Splunkbase release API

