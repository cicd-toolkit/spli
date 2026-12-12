## spli splunkbase app ownership update

Change an app's ownership details

### Synopsis

Change the ownership details you name: the PM and EM owners, the BOM URL, and
who the app is attributed to. Only the app's editors can do this.

PATCH /api/v2/apps/{app_id}/ownership/

```
spli splunkbase app ownership update <app_id> [flags]
```

### Options

```
      --attribution-type string   Who the app is publicly attributed to (Splunk, Cisco, Partner, Individual)
      --bom-url string            BOM URL for the app
      --data string               Body fields as a JSON object, or @file to read them from a file; flags override them
      --em-owner string           Username of the app's EM owner
  -h, --help[=true|false]         Show help for update
      --jsonpath string           Part of the output to print, as a gjson path (default "@pretty")
      --pm-owner string           Username of the app's PM owner
```

### SEE ALSO

* [spli splunkbase app ownership](spli_splunkbase_app_ownership.md)	 - Show and change who an app is attributed to

