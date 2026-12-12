## spli splunkbase release list

List releases for an app

### Synopsis

List releases for an app.

GET /api/v2/apps/{app_id}/releases/

```
spli splunkbase release list <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for list
      --jsonpath string     gjson path selecting what to print (default "@pretty")
      --limit int           Number of results to return per page
      --page int            A page number within the paginated result set
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - Splunkbase release API

