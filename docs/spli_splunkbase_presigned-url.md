## spli splunkbase presigned-url

Get a one-time form for sending a package to storage

### Synopsis

Get the URL and the form fields with which to send a package file straight to
Splunkbase's storage. After sending the file, register it with "splunkbase app
upload", passing the form's key as --s3-key.

"splunkbase upload" does all of these steps in one command. Each user has a
monthly upload quota.

POST /api/v2/presigned_url/

```
spli splunkbase presigned-url [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read them from a file; flags override them
      --filename string     Original filename of the package (e.g. 'my_app-1.0.0.tgz') (required)
  -h, --help[=true|false]   Show help for presigned-url
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase](spli_splunkbase.md)	 - Search, edit and publish apps on Splunkbase

