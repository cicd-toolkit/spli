## spli splunkbase release update

Change some of a release's details

### Synopsis

Change the details of a release that you name and leave the others as they are.
<release_id> is the release's version, such as 1.0.0, or its number.

PATCH /api/v2/apps/{app_id}/releases/{release_id}/

```
spli splunkbase release update <app_id> <release_id> [flags]
```

### Options

```
      --cim-versions strings              CIM version strings compatible with this release, e.g. ["4.x", "5.x"]
      --data string                       Body fields as a JSON object, or @file to read them from a file; flags override them
      --fips-compatibility[=true|false]   Whether this release is compatible with FIPS requirements
  -h, --help[=true|false]                 Show help for update
      --jsonpath string                   Part of the output to print, as a gjson path (default "@pretty")
      --platform string                   The operating system platform for this release (independent, linux, windows, freebsd, sunos, aix, darwin)
      --product-versions strings          Product version strings compatible with this release, e.g. ["9.1", "9.2"]
      --public[=true|false]               Whether this release is publicly visible
      --published-datetime string         When this release was published
      --release-notes string              Markdown-formatted release notes provided by the publisher
      --schedule-release string           When this release is scheduled to become public
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - List, edit and download the releases of an app

