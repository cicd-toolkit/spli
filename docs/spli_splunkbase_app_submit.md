## spli splunkbase app submit

Submit a draft app for publication

### Synopsis

Submit a draft app for publication. While a required field is missing the API
refuses the call and names it; "splunkbase app required-fields" lists them
beforehand.

A submitted app can no longer be deleted, only archived.

The current Splunk Developer Agreement is accepted for the app first, in your
name, unless the app accepted it already; --accept-agreement=false leaves it
unaccepted.

POST /api/v2/apps/{app_id}/submit/

```
spli splunkbase app submit <app_id> [flags]
```

### Options

```
      --accept-agreement[=true|false]   Accept the current Splunk Developer Agreement for the app, unless it is accepted already (default true)
  -h, --help[=true|false]               Show help for submit
      --jsonpath string                 Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Create, edit and publish apps

