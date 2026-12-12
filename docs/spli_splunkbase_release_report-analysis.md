## spli splunkbase release report-analysis

Get a link to the analysis of a failed release

### Synopsis

Get a link, valid for one hour, to the analysis of a release's AppInspect
report. Only releases that failed validation have one.

GET /api/v2/apps/{app_id}/releases/{release_id}/report_analysis/

```
spli splunkbase release report-analysis <app_id> <release_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for report-analysis
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - List, edit and download the releases of an app

