## spli splunkbase release validation-report-html

Show a release's AppInspect report as HTML

### Synopsis

Print the AppInspect validation report of a release as an HTML page. Redirect it
to a file to open it in a browser.

GET /api/v2/apps/{app_id}/releases/{release_id}/validation_report_html/

```
spli splunkbase release validation-report-html <app_id> <release_id> [flags]
```

### Options

```
      --download string     Set to any value to get the report as a file attachment
  -h, --help[=true|false]   Show help for validation-report-html
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - List, edit and download the releases of an app

