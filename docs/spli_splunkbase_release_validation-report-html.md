## spli splunkbase release validation-report-html

Get the AppInspect validation report for a release, rendered as HTML

### Synopsis

Get the AppInspect validation report for a release, rendered as HTML. Pass download as a query parameter to receive it as a file attachment instead of inline HTML.

GET /api/v2/apps/{app_id}/releases/{release_id}/validation_report_html/

```
spli splunkbase release validation-report-html <app_id> <release_id> [flags]
```

### Options

```
      --download string     
  -h, --help[=true|false]   help for validation-report-html
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - Splunkbase release API

