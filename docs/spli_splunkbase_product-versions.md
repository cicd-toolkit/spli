## spli splunkbase product-versions

List the Splunk product versions

### Synopsis

List the versions of a product that an app can declare compatibility with.
--product picks the product, splunk by default.

GET /api/v2/product_versions/

```
spli splunkbase product-versions [flags]
```

### Options

```
  -h, --help[=true|false]       Show help for product-versions
      --jsonpath string         Part of the output to print, as a gjson path (default "@pretty")
      --product string          Product name to scope versions to
      --version-string string   Filter by exact version string, e.g. '10.6'
```

### SEE ALSO

* [spli splunkbase](spli_splunkbase.md)	 - Search, edit and publish apps on Splunkbase

