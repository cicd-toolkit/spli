## spli splunkbase app get

Get app details by app_id (string) or numeric ID

### Synopsis

Get app details by app_id (string) or numeric ID. Editors/owners receive additional editor-only fields in the response.

GET /api/v2/apps/{app_id}/

```
spli splunkbase app get <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for get
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Splunkbase app API

