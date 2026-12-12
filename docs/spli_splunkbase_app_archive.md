## spli splunkbase app archive

Archive an app

### Synopsis

Archive an app, for the reason given in --archive-reason. Only the app's editors
can do this. "splunkbase app reinstate" undoes it.

POST /api/v2/apps/{app_id}/archive/

```
spli splunkbase app archive <app_id> [flags]
```

### Options

```
      --archive-reason string   The reason the app is being archived
      --data string             Body fields as a JSON object, or @file to read them from a file; flags override them
  -h, --help[=true|false]       Show help for archive
      --jsonpath string         Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Create, edit and publish apps

