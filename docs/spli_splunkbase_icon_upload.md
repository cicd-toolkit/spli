## spli splunkbase icon upload

Upload an app's icon image, overriding the one extracted from its package during validation (if any)

### Synopsis

Upload an app's icon image, overriding the one extracted from its package during validation (if any). Send the PNG as the file form field.

POST /api/v2/apps/{app_id}/icon/

```
spli splunkbase icon upload <app_id> [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read it from a file; flags override it
      --file string         The app icon as a PNG image (required) (path of the file to upload)
  -h, --help[=true|false]   help for upload
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase icon](spli_splunkbase_icon.md)	 - Splunkbase icon API

