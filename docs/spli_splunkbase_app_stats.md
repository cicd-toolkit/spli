## spli splunkbase app stats

Get download/usage statistics for an app, aggregated by category and chart type over a date range

### Synopsis

Get download/usage statistics for an app, aggregated by category and chart type over a date range. Restricted to app editors.

GET /api/v2/apps/{app_id}/stats/

```
spli splunkbase app stats <app_id> [flags]
```

### Options

```
      --category string     (inst_app_version, inst_product, inst_country, inst_platform, dl_app_version, dl_origin, dl_country, dp_view) (required)
      --chart-type string   (bar, donut) (required)
      --end-date string     (required)
  -h, --help[=true|false]   help for stats
      --jsonpath string     gjson path selecting what to print (default "@pretty")
      --start-date string   (required)
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Splunkbase app API

