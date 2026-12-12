## spli splunkbase app inquire

Show where to ask for access to a restricted app

### Synopsis

Print the URL where access to a restricted app is requested. An app that anyone
can download has none.

GET /api/v2/apps/{app_id}/inquire/

```
spli splunkbase app inquire <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for inquire
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Create, edit and publish apps

