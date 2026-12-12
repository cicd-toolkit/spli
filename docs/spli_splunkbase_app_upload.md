## spli splunkbase app upload

Upload a new package for an app using a presigned S3 URL

### Synopsis

Upload a new package for an app using a presigned S3 URL. First obtain a presigned URL via POST /api/v2/presigned_url/, upload the package file to S3, then call this endpoint with the returned s3_key. After upload, poll GET /api/v2/apps/validation/{package_id}/ with the returned package ID to check validation status.

POST /api/v2/apps/{app_id}/upload/

```
spli splunkbase app upload <app_id> [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read it from a file; flags override it
      --filename string     Original filename of the package (e.g. 'my_app-1.0.0.tgz') (required)
  -h, --help[=true|false]   help for upload
      --jsonpath string     gjson path selecting what to print (default "@pretty")
      --s3-key string       S3 object key returned by POST /api/v2/presigned_url/ after uploading the package to S3 (required)
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Splunkbase app API

