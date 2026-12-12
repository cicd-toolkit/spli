## spli splunkbase package in-progress

Show whether a package is being validated

### Synopsis

Show whether one of the app's packages is being validated right now.

GET /api/v2/apps/{app_id}/packages/in_progress/

```
spli splunkbase package in-progress <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for in-progress
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase package](spli_splunkbase_package.md)	 - Inspect the packages uploaded for an app

