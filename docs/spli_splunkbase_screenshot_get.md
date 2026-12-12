## spli splunkbase screenshot get

Show one screenshot

### Synopsis

Show one screenshot of an app: its ID and its URL.

GET /api/v2/apps/{app_id}/screenshots/{screenshot_id}/

```
spli splunkbase screenshot get <app_id> <screenshot_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for get
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase screenshot](spli_splunkbase_screenshot.md)	 - Manage the screenshots of an app

