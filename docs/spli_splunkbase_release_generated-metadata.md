## spli splunkbase release generated-metadata

Show the listing texts generated for a release

### Synopsis

Show the texts Splunkbase generated for a release with AI: summary, description,
installation and troubleshooting. A release that was not analysed has the status
UNAVAILABLE and no result.

GET /api/v2/apps/{app_id}/releases/{release_id}/generated_metadata/

```
spli splunkbase release generated-metadata <app_id> <release_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for generated-metadata
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - List, edit and download the releases of an app

