## spli splunkbase owner-transfer list

List requests to take over an app

### Synopsis

List the requests to transfer an app's ownership that are addressed to you, one
per app, in their latest state: event is create while a request is pending,
accept once it was accepted, and cancel if it was declined or withdrawn.

An owner starts a transfer with "splunkbase app owner set".

GET /api/v2/owner_transfers/

```
spli splunkbase owner-transfer list [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for list
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
      --limit int           Number of results to return per page
      --page int            A page number within the paginated result set
```

### SEE ALSO

* [spli splunkbase owner-transfer](spli_splunkbase_owner-transfer.md)	 - Answer requests to take over an app

