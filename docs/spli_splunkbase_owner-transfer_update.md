## spli splunkbase owner-transfer update

Accept or cancel a request to take over an app

### Synopsis

Answer a request to transfer an app's ownership, with --event:

  accept  take the app over; only the user it is offered to can do this,
          and the previous owner becomes an editor
  cancel  decline the request, or withdraw it as the app's owner

Only a pending request can be answered. "splunkbase owner-transfer list" shows
the requests and their IDs.

PATCH /api/v2/owner_transfers/{owner_transfer_id}/

```
spli splunkbase owner-transfer update <owner_transfer_id> [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read them from a file; flags override them
      --event string        Your answer to the request (accept, cancel)
  -h, --help[=true|false]   Show help for update
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase owner-transfer](spli_splunkbase_owner-transfer.md)	 - Answer requests to take over an app

