## spli splunkbase app required-fields

Get which fields must be filled in before a draft app can be submitted for publication

### Synopsis

Get which fields must be filled in before a draft app can be submitted for publication. Required fields change based on the app's current state.

GET /api/v2/apps/{app_id}/required_fields/

```
spli splunkbase app required-fields <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for required-fields
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Splunkbase app API

