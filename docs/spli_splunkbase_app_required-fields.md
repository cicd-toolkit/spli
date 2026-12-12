## spli splunkbase app required-fields

List what a draft app needs before it can be submitted

### Synopsis

List the fields a draft app must have before it can be submitted, and which of
them are still missing. The list depends on the app's state.

GET /api/v2/apps/{app_id}/required_fields/

```
spli splunkbase app required-fields <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for required-fields
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Create, edit and publish apps

