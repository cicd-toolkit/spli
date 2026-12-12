## spli splunkbase screenshot upload

Upload a screenshot

### Synopsis

Upload an image as a screenshot of the app. An app holds five at most.

POST /api/v2/apps/{app_id}/screenshots/

```
spli splunkbase screenshot upload <app_id> [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read them from a file; flags override them
      --file string         Screenshot image (required) (path of the file to upload)
  -h, --help[=true|false]   Show help for upload
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase screenshot](spli_splunkbase_screenshot.md)	 - Manage the screenshots of an app

