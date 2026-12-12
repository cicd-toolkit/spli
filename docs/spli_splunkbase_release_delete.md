## spli splunkbase release delete

Delete a release

### Synopsis

Delete a release. The app's default release, and a release that was ever public,
cannot be deleted.

DELETE /api/v2/apps/{app_id}/releases/{release_id}/

```
spli splunkbase release delete <app_id> <release_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for delete
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - List, edit and download the releases of an app

