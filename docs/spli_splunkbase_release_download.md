## spli splunkbase release download

Download a release's package

### Synopsis

Download the package of a release and print the path it was saved to: its
published file name in the current directory, or the file named with --output.
<release_id> is the release's version, such as 1.0.0, or its number.

GET /api/v2/apps/{app_id}/releases/{release_id}/download/

```
spli splunkbase release download <app_id> <release_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for download
      --lead string         Your analytics consent for this download (true, false)
  -o, --output string       File to write the package to (default: its published file name)
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - List, edit and download the releases of an app

