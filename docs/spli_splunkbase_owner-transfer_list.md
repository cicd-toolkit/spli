## spli splunkbase owner-transfer list

List app-ownership transfer requests addressed to you, one per app, in their latest state. event is create while a request is pending, accept once it was accepted and cancel if it was declined or withdrawn

### Synopsis

List app-ownership transfer requests addressed to you, one per app, in their latest state. event is create while a request is pending, accept once it was accepted and cancel if it was declined or withdrawn. To start a transfer, the app owner sends the new owner's username as created_by to PATCH /api/v2/apps/{app_id}/owner_update/; ownership changes only when that user accepts.

GET /api/v2/owner_transfers/

```
spli splunkbase owner-transfer list [flags]
```

### Options

```
  -h, --help[=true|false]   help for list
      --jsonpath string     gjson path selecting what to print (default "@pretty")
      --limit int           Number of results to return per page
      --page int            A page number within the paginated result set
```

### SEE ALSO

* [spli splunkbase owner-transfer](spli_splunkbase_owner-transfer.md)	 - Splunkbase owner-transfer API

