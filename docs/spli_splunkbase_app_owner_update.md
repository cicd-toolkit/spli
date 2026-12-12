## spli splunkbase app owner update

Offer an app to a new owner, sent as PATCH

### Synopsis

The same as "splunkbase app owner set"; the API accepts both methods.

PATCH /api/v2/apps/{app_id}/owner_update/

```
spli splunkbase app owner update <app_id> [flags]
```

### Options

```
      --created-by string   Username of the user to transfer ownership to
      --data string         Body fields as a JSON object, or @file to read them from a file; flags override them
  -h, --help[=true|false]   Show help for update
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app owner](spli_splunkbase_app_owner.md)	 - Offer an app to a new owner

