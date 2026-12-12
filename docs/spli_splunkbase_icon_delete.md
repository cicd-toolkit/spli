## spli splunkbase icon delete

Remove an app's icon image

### Synopsis

Remove an app's icon image. By default, an app's icon is extracted from its package during validation - this removes it without replacing it.

DELETE /api/v2/apps/{app_id}/icon/

```
spli splunkbase icon delete <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for delete
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase icon](spli_splunkbase_icon.md)	 - Splunkbase icon API

