## spli splunkbase app get

Show an app

### Synopsis

Show an app's details. <app_id> is the app's ID, either its name, such as
Splunk_TA_windows, or its number. Editors and owners of the app see more fields.

GET /api/v2/apps/{app_id}/

```
spli splunkbase app get <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for get
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Create, edit and publish apps

