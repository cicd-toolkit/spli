## spli splunkbase app stats

Show an app's install, download and view statistics

### Synopsis

Show an app's statistics over a date range, as the series of one chart:
--category says what is counted and how it is split, --chart-type the kind of
chart. Only the app's editors can do this.

GET /api/v2/apps/{app_id}/stats/

```
spli splunkbase app stats <app_id> [flags]
```

### Options

```
      --category string     What to count and how to split it: installs (inst_*), downloads (dl_*) or views of the listing page (dp_view) (inst_app_version, inst_product, inst_country, inst_platform, dl_app_version, dl_origin, dl_country, dp_view) (required)
      --chart-type string   Kind of chart the series is for (bar, donut) (required)
      --end-date string     Last day of the range, as YYYY-MM-DD (required)
  -h, --help[=true|false]   Show help for stats
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
      --start-date string   First day of the range, as YYYY-MM-DD (required)
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Create, edit and publish apps

