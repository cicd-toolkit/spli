## spli splunkbase app approval

Show an app's approval status

### Synopsis

Show whether the app's latest submission was approved, and the reasons if it was
rejected.

GET /api/v2/apps/{app_id}/approval/

```
spli splunkbase app approval <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for approval
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Create, edit and publish apps

