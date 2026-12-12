## spli splunkbase agreement owner-accept

Accept an app's Developer Agreement as its owner

### Synopsis

Record the app owner's acceptance of the Splunk Developer Agreement, which
Splunkbase requires before the app can be submitted. <agreement_id> is the ID
that "splunkbase agreement get" prints.

"splunkbase upload" and "splunkbase app submit" do this for you.

POST /api/v2/apps/{app_id}/agreements/{agreement_id}/owner_accept/

```
spli splunkbase agreement owner-accept <app_id> <agreement_id> [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for owner-accept
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase agreement](spli_splunkbase_agreement.md)	 - Read and accept the Splunk Developer Agreement

