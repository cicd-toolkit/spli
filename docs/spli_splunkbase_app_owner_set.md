## spli splunkbase app owner set

Offer an app to a new owner

### Synopsis

Start transferring an app to the user named in --created-by. Only the app's
owner can do this.

Ownership changes once that user accepts, with "splunkbase owner-transfer update
<id> --event accept". Until then the request is pending, and the app can have no
other.

POST /api/v2/apps/{app_id}/owner_update/

```
spli splunkbase app owner set <app_id> [flags]
```

### Options

```
      --created-by string   Username of the user to transfer ownership to
      --data string         Body fields as a JSON object, or @file to read them from a file; flags override them
  -h, --help[=true|false]   Show help for set
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase app owner](spli_splunkbase_app_owner.md)	 - Offer an app to a new owner

