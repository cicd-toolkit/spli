## spli splunkbase release delete

Delete a release

### Synopsis

Delete a release. The app's default release, or a release that has ever been made public, cannot be deleted.

DELETE /api/v2/apps/{app_id}/releases/{release_id}/

```
spli splunkbase release delete <app_id> <release_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for delete
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - Splunkbase release API

