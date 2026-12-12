## spli splunkbase app ownership replace

Change an app's ownership details, sent as PUT

### Synopsis

The same as "splunkbase app ownership update"; the API accepts both methods.

PUT /api/v2/apps/{app_id}/ownership/

```
spli splunkbase app ownership replace <app_id> [flags]
```

### Options

```
      --attribution-type string   Who the app is publicly attributed to (Splunk, Cisco, Partner, Individual)
      --bom-url string            BOM URL for the app
      --data string               Body fields as a JSON object, or @file to read them from a file; flags override them
      --em-owner string           Username of the app's EM owner
  -h, --help[=true|false]         Show help for replace
      --jsonpath string           Part of the output to print, as a gjson path (default "@pretty")
      --pm-owner string           Username of the app's PM owner
```

### SEE ALSO

* [spli splunkbase app ownership](spli_splunkbase_app_ownership.md)	 - Show and change who an app is attributed to

