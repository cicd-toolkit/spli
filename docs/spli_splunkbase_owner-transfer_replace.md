## spli splunkbase owner-transfer replace

Accept or cancel a request to take over an app, sent as PUT

### Synopsis

The same as "splunkbase owner-transfer update", with --event required.

PUT /api/v2/owner_transfers/{owner_transfer_id}/

```
spli splunkbase owner-transfer replace <owner_transfer_id> [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read them from a file; flags override them
      --event string        Your answer to the request (accept, cancel) (required)
  -h, --help[=true|false]   Show help for replace
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase owner-transfer](spli_splunkbase_owner-transfer.md)	 - Answer requests to take over an app

