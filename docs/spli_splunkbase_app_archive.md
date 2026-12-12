## spli splunkbase app archive

Archive an app, providing a reason

### Synopsis

Archive an app, providing a reason. Restricted to app editors.

POST /api/v2/apps/{app_id}/archive/

```
spli splunkbase app archive <app_id> [flags]
```

### Options

```
      --archive-reason string   The reason the app is being archived
      --data string             Body fields as a JSON object, or @file to read it from a file; flags override it
  -h, --help[=true|false]       help for archive
      --jsonpath string         gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Splunkbase app API

