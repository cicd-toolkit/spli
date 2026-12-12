## spli splunkbase release report-analysis

Get presigned link to AppInspect report analysis for a release valid for 1 hour

### Synopsis

Get presigned link to AppInspect report analysis for a release valid for 1 hour. Only available for releases that failed AppInspect validation.

GET /api/v2/apps/{app_id}/releases/{release_id}/report_analysis/

```
spli splunkbase release report-analysis <app_id> <release_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for report-analysis
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - Splunkbase release API

