## spli splunkbase package list

List the packages uploaded for an app

### Synopsis

List the packages uploaded for an app, with the outcome of their validation and
the release each one became.

GET /api/v2/apps/{app_id}/packages/

```
spli splunkbase package list <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for list
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
      --limit int           Number of results to return per page
      --page int            A page number within the paginated result set
```

### SEE ALSO

* [spli splunkbase package](spli_splunkbase_package.md)	 - Inspect the packages uploaded for an app

