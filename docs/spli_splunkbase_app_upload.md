## spli splunkbase app upload

Register a package already sent to storage

### Synopsis

Tell Splunkbase that a package was sent to the storage that "splunkbase
presigned-url" named, giving its --filename and --s3-key. The ID of the new
package is printed; "splunkbase package validation" reports how its validation
went.

"splunkbase upload" does all of these steps in one command.

POST /api/v2/apps/{app_id}/upload/

```
spli splunkbase app upload <app_id> [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read them from a file; flags override them
      --filename string     Original filename of the package (e.g. 'my_app-1.0.0.tgz') (required)
  -h, --help[=true|false]   Show help for upload
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
      --s3-key string       Key of the uploaded file: the key field of the form that presigned-url returned (required)
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Create, edit and publish apps

