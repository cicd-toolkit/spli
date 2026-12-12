## spli splunkbase screenshot upload

Upload a screenshot for an app, up to 5 per app

### Synopsis

Upload a screenshot for an app, up to 5 per app.

POST /api/v2/apps/{app_id}/screenshots/

```
spli splunkbase screenshot upload <app_id> [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read it from a file; flags override it
      --file string         Screenshot image (required) (path of the file to upload)
  -h, --help[=true|false]   help for upload
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase screenshot](spli_splunkbase_screenshot.md)	 - Splunkbase screenshot API

