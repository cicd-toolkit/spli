## spli splunkbase icon upload

Upload an app's icon

### Synopsis

Upload a PNG image as the app's icon, replacing the one taken from its package.
The icon's URL is printed.

POST /api/v2/apps/{app_id}/icon/

```
spli splunkbase icon upload <app_id> [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read them from a file; flags override them
      --file string         The app icon as a PNG image (required) (path of the file to upload)
  -h, --help[=true|false]   Show help for upload
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase icon](spli_splunkbase_icon.md)	 - Upload or remove an app's icon

