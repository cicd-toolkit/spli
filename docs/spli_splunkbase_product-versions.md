## spli splunkbase product-versions

List product versions available for compatibility filtering, optionally scoped to a single product via the product query parameter (defaults to 'splunk')

### Synopsis

List product versions available for compatibility filtering, optionally scoped to a single product via the product query parameter (defaults to 'splunk').

GET /api/v2/product_versions/

```
spli splunkbase product-versions [flags]
```

### Options

```
  -h, --help[=true|false]       help for product-versions
      --jsonpath string         gjson path selecting what to print (default "@pretty")
      --product string          Product name to scope versions to
      --version-string string   Filter by exact version string, e.g. '10.6'
```

### SEE ALSO

* [spli splunkbase](spli_splunkbase.md)	 - Work with Splunkbase

