## spli splunkbase screenshot update

Move a screenshot

### Synopsis

Move a screenshot to the position given in --order, counted from zero, among the
app's screenshots.

PATCH /api/v2/apps/{app_id}/screenshots/{screenshot_id}/

```
spli splunkbase screenshot update <app_id> <screenshot_id> [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read them from a file; flags override them
  -h, --help[=true|false]   Show help for update
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
      --order int           New zero-based position of the screenshot among the app's screenshots
```

### SEE ALSO

* [spli splunkbase screenshot](spli_splunkbase_screenshot.md)	 - Manage the screenshots of an app

