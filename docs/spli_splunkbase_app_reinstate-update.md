## spli splunkbase app reinstate-update

Bring an archived app back, sent as PATCH

### Synopsis

The same as "splunkbase app reinstate"; the API accepts both methods.

PATCH /api/v2/apps/{app_id}/reinstate/

```
spli splunkbase app reinstate-update <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for reinstate-update
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Create, edit and publish apps

