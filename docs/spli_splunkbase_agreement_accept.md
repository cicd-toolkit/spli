## spli splunkbase agreement accept

Accept an app's Developer Agreement as yourself

### Synopsis

Record your own acceptance of the Splunk Developer Agreement for an app.
<agreement_id> is the ID that "splunkbase agreement get" prints.

Submitting an app needs the owner's acceptance instead: see "splunkbase
agreement owner-accept".

POST /api/v2/apps/{app_id}/agreements/{agreement_id}/accept/

```
spli splunkbase agreement accept <app_id> <agreement_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for accept
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase agreement](spli_splunkbase_agreement.md)	 - Read and accept the Splunk Developer Agreement

