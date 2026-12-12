## spli splunkbase app delete

Delete a draft app

### Synopsis

Delete an app that is still a draft. An app that was submitted can only be
archived.

DELETE /api/v2/apps/{app_id}/

```
spli splunkbase app delete <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for delete
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Create, edit and publish apps

