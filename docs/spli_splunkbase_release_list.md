## spli splunkbase release list

List an app's releases

### Synopsis

List the releases of an app, with their version, size, checksums and whether
they passed validation.

GET /api/v2/apps/{app_id}/releases/

```
spli splunkbase release list <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for list
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
      --limit int           Number of results to return per page
      --page int            A page number within the paginated result set
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - List, edit and download the releases of an app

