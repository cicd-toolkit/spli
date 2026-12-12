## spli splunkbase app reinstate-update

Reinstate a manually archived app, if it currently meets reinstatement criteria

### Synopsis

Reinstate a manually archived app, if it currently meets reinstatement criteria.

PATCH /api/v2/apps/{app_id}/reinstate/

```
spli splunkbase app reinstate-update <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for reinstate-update
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Splunkbase app API

