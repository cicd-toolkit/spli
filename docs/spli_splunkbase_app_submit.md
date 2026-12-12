## spli splunkbase app submit

Submit a draft app for publication

### Synopsis

Submit a draft app for publication. Fails if required fields are incomplete - use /required_fields to check readiness first.

POST /api/v2/apps/{app_id}/submit/

```
spli splunkbase app submit <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for submit
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Splunkbase app API

