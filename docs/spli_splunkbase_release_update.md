## spli splunkbase release update

Partially update a release by SemVer name (e.g. 1.0.0) or numeric ID

### Synopsis

Partially update a release by SemVer name (e.g. 1.0.0) or numeric ID. The parent app can be identified by string or numeric app ID.

PATCH /api/v2/apps/{app_id}/releases/{release_id}/

```
spli splunkbase release update <app_id> <release_id> [flags]
```

### Options

```
      --cim-versions strings              CIM version strings compatible with this release, e.g. ["4.x", "5.x"]
      --data string                       Body fields as a JSON object, or @file to read it from a file; flags override it
      --fips-compatibility[=true|false]   Whether this release is compatible with FIPS requirements
  -h, --help[=true|false]                 help for update
      --jsonpath string                   gjson path selecting what to print (default "@pretty")
      --platform string                   The operating system platform for this release (independent, linux, windows, freebsd, sunos, aix, darwin)
      --product-versions strings          Product version strings compatible with this release, e.g. ["9.1", "9.2"]
      --public[=true|false]               Whether this release is publicly visible
      --published-datetime string         When this release was published
      --release-notes string              Markdown-formatted release notes provided by the publisher
      --schedule-release string           When this release is scheduled to become public
```

### SEE ALSO

* [spli splunkbase release](spli_splunkbase_release.md)	 - Splunkbase release API

