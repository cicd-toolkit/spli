## spli splunkbase release download

Download a package for a given release

### Synopsis

Download a package for a given release. The app can be identified by string app_id or numeric ID. The release can be identified by SemVer name (e.g. 1.0.0) or numeric ID. This endpoint will return a 302 redirect to the file's CDN URL if the download is successful.

GET /api/v2/apps/{app_id}/releases/{release_id}/download/

```
spli splunkbase release download <app_id> <release_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for download
      --lead string         Analytics consent (true, false)
  -o, --output string       File to write the package to (default: its published file name)
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - Splunkbase release API

