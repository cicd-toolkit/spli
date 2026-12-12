## spli splunkbase agreement owner-accept

Record the app owner's acceptance of the Splunk Developer Agreement

### Synopsis

Record the app owner's acceptance of the Splunk Developer Agreement. Required when submitting an app.

POST /api/v2/apps/{app_id}/agreements/{agreement_id}/owner_accept/

```
spli splunkbase agreement owner-accept <app_id> <agreement_id> [flags]
```

### Options

```
  -h, --help[=true|false]   help for owner-accept
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase agreement](spli_splunkbase_agreement.md)	 - Splunkbase agreement API

