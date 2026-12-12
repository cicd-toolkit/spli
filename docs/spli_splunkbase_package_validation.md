## spli splunkbase package validation

Poll for the validation result of an uploaded package

### Synopsis

Poll for the validation result of an uploaded package. If validation is still in progress, long-polls for up to 25 seconds before returning a pending result.

GET /api/v2/apps/validation/{package_id}/

```
spli splunkbase package validation <package_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for validation
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase package](spli_splunkbase_package.md)	 - Splunkbase package API

