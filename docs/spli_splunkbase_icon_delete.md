## spli splunkbase icon delete

Remove an app's icon

### Synopsis

Remove an app's icon without replacing it. By default the icon comes from the
app's package.

DELETE /api/v2/apps/{app_id}/icon/

```
spli splunkbase icon delete <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for delete
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase icon](spli_splunkbase_icon.md)	 - Upload or remove an app's icon

