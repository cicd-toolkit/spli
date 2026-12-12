## spli splunkbase app ownership replace

Update a subset of an app's ownership and attribution metadata

### Synopsis

Update a subset of an app's ownership and attribution metadata. Restricted to app editors.

PUT /api/v2/apps/{app_id}/ownership/

```
spli splunkbase app ownership replace <app_id> [flags]
```

### Options

```
      --attribution-type string   Who the app is publicly attributed to (Splunk, Cisco, Partner, Individual)
      --bom-url string            BOM URL for the app
      --data string               Body fields as a JSON object, or @file to read it from a file; flags override it
      --em-owner string           Username of the app's EM owner
  -h, --help[=true|false]         help for replace
      --jsonpath string           gjson path selecting what to print (default "@pretty")
      --pm-owner string           Username of the app's PM owner
```

### SEE ALSO

* [spli splunkbase app ownership](spli_splunkbase_app_ownership.md)	 - Splunkbase app ownership API

