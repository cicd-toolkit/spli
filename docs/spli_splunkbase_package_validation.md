## spli splunkbase package validation

Show the validation result of an uploaded package

### Synopsis

Show whether an uploaded package passed validation, and why not if it failed.
While the validation is running, the call waits up to 25 seconds before
answering that it is pending.

GET /api/v2/apps/validation/{package_id}/

```
spli splunkbase package validation <package_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for validation
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase package](spli_splunkbase_package.md)	 - Inspect the packages uploaded for an app

