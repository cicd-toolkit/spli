## spli splunkbase app leads

List who downloaded an app

### Synopsis

List the leads of an app, the users who downloaded it, as JSON or, with --format
csv, as CSV. Only the app's editors can do this.

GET /api/v2/apps/{app_id}/leads/

```
spli splunkbase app leads <app_id> [flags]
```

### Options

```
      --end string                 End date (YYYY-MM-DD)
      --format string              Format of the list: json, the default, or csv
  -h, --help[=true|false]          Show help for leads
      --include-all[=true|false]   Include all downloads in the list
      --jsonpath string            Part of the output to print, as a gjson path (default "@pretty")
      --start string               Start date (YYYY-MM-DD)
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Create, edit and publish apps

