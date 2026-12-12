## spli splunkbase app leads

Download leads for an app's detail page, as JSON or CSV

### Synopsis

Download leads for an app's detail page, as JSON or CSV. Restricted to app editors.

GET /api/v2/apps/{app_id}/leads/

```
spli splunkbase app leads <app_id> [flags]
```

### Options

```
      --end string                 End date (YYYY-MM-DD)
      --format string              Response format
  -h, --help[=true|false]          help for leads
      --include-all[=true|false]   Include all downloads
      --jsonpath string            gjson path selecting what to print (default "@pretty")
      --start string               Start date (YYYY-MM-DD)
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Splunkbase app API

