## spli splunkbase app ownership get

Show who an app is attributed to

### Synopsis

Show an app's ownership details: its PM and EM owners, its BOM URL, and whether
it is attributed to Splunk, Cisco, a partner or an individual. Only the app's
editors can do this.

GET /api/v2/apps/{app_id}/ownership/

```
spli splunkbase app ownership get <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for get
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app ownership](spli_splunkbase_app_ownership.md)	 - Show and change who an app is attributed to

