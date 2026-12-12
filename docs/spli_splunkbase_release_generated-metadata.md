## spli splunkbase release generated-metadata

Get AI-generated metadata for a release

### Synopsis

Get AI-generated metadata for a release. A release that has no analysis returns status UNAVAILABLE with a null result.

GET /api/v2/apps/{app_id}/releases/{release_id}/generated_metadata/

```
spli splunkbase release generated-metadata <app_id> <release_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for generated-metadata
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - Splunkbase release API

