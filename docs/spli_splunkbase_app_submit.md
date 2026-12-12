## spli splunkbase app submit

Submit a draft app for publication

### Synopsis

Submit a draft app for publication. Fails if required fields are incomplete - use /required_fields to check readiness first.

POST /api/v2/apps/{app_id}/submit/

The current Splunk Developer Agreement is accepted for the app first, in your name,
unless the app accepted it already; --accept-agreement=false leaves it unaccepted.

```
spli splunkbase app submit <app_id> [flags]
```

### Options

```
      --accept-agreement[=true|false]   accept the current Splunk Developer Agreement for the app, unless it has been accepted already (default true)
  -h, --help[=true|false]               help for submit
      --jsonpath string                 gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Splunkbase app API

