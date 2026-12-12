## spli splunkbase package get

Show one uploaded package

### Synopsis

Show one package uploaded for an app: the outcome of its validation and the
release it became.

GET /api/v2/apps/{app_id}/packages/{package_id}/

```
spli splunkbase package get <app_id> <package_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for get
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase package](spli_splunkbase_package.md)	 - Inspect the packages uploaded for an app

