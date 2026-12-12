## spli splunkbase app reinstate

Reinstate a manually archived app, if it currently meets reinstatement criteria

### Synopsis

Reinstate a manually archived app, if it currently meets reinstatement criteria.

POST /api/v2/apps/{app_id}/reinstate/

```
spli splunkbase app reinstate <app_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for reinstate
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Splunkbase app API

