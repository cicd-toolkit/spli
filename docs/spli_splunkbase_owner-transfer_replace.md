## spli splunkbase owner-transfer replace

Respond to an app-ownership transfer request

### Synopsis

Respond to an app-ownership transfer request. Send event as: accept - accept the transfer. Only the user it is addressed to can do this. You become the app's owner, and the previous owner becomes an editor.cancel - decline the request (the user it is addressed to) or withdraw it (the app's owner).Only pending requests can be changed; responding to one that was already accepted or cancelled fails. The app owner can find a pending request's ID in pending_owner_transfer_event in the app details.

PUT /api/v2/owner_transfers/{owner_transfer_id}/

```
spli splunkbase owner-transfer replace <owner_transfer_id> [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read it from a file; flags override it
      --event string        Your response to the request: accept or cancel. create is not accepted (create, cancel, accept) (required)
  -h, --help[=true|false]   help for replace
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase owner-transfer](spli_splunkbase_owner-transfer.md)	 - Splunkbase owner-transfer API

