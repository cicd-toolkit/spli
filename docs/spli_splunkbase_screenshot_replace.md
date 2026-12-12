## spli splunkbase screenshot replace

Set a screenshot's display order among an app's screenshots

### Synopsis

Set a screenshot's display order among an app's screenshots.

PUT /api/v2/apps/{app_id}/screenshots/{screenshot_id}/

```
spli splunkbase screenshot replace <app_id> <screenshot_id> [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read it from a file; flags override it
  -h, --help[=true|false]   help for replace
      --jsonpath string     gjson path selecting what to print (default "@pretty")
      --order int           New zero-based position of the screenshot among the app's screenshots (required)
```

### SEE ALSO

* [spli splunkbase screenshot](spli_splunkbase_screenshot.md)	 - Splunkbase screenshot API

