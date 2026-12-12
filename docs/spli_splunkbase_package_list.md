## spli splunkbase package list

List uploaded packages for an app

### Synopsis

List uploaded packages for an app.

GET /api/v2/apps/{app_id}/packages/

```
spli splunkbase package list <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for list
      --jsonpath string     gjson path selecting what to print (default "@pretty")
      --limit int           Number of results to return per page
      --page int            A page number within the paginated result set
```

### SEE ALSO

* [spli splunkbase package](spli_splunkbase_package.md)	 - Splunkbase package API

