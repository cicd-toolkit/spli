## spli splunkbase app reinstate

Bring an archived app back

### Synopsis

Reinstate an app that was archived by hand. The API refuses it for a draft and
for an app that is not archived.

POST /api/v2/apps/{app_id}/reinstate/

```
spli splunkbase app reinstate <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for reinstate
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Create, edit and publish apps

