## spli splunkbase presigned-url

Returns a presigned S3 POST URL and required form fields for uploading a release package directly to S3

### Synopsis

Returns a presigned S3 POST URL and required form fields for uploading a release package directly to S3. Upload the file with the returned url/fields, then reference the resulting object's S3 key when creating the release. Subject to a monthly upload quota per user.

POST /api/v2/presigned_url/

```
spli splunkbase presigned-url [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read it from a file; flags override it
      --filename string     Original filename of the package (e.g. 'my_app-1.0.0.tgz') (required)
  -h, --help[=true|false]   help for presigned-url
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase](spli_splunkbase.md)	 - Work with Splunkbase

