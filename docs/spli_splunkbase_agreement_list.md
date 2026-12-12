## spli splunkbase agreement list

List the agreement versions an app's owner accepted

### Synopsis

List the versions of the Splunk Developer Agreement that the app's owner has
accepted, one entry per version.

GET /api/v2/apps/{app_id}/agreements/

```
spli splunkbase agreement list <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for list
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase agreement](spli_splunkbase_agreement.md)	 - Read and accept the Splunk Developer Agreement

