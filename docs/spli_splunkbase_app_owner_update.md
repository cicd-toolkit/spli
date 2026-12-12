## spli splunkbase app owner update

Update fields that only the app owner can change

### Synopsis

Update fields that only the app owner can change.

PATCH /api/v2/apps/{app_id}/owner_update/

```
spli splunkbase app owner update <app_id> [flags]
```

### Options

```
      --created-by string   Username of the user to transfer ownership to
      --data string         Body fields as a JSON object, or @file to read it from a file; flags override it
  -h, --help[=true|false]   help for update
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app owner](spli_splunkbase_app_owner.md)	 - Splunkbase app owner API

