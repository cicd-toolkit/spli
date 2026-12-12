## spli splunkbase invitation replace

Accept or revoke an invitation, sent as PUT

### Synopsis

The same as "splunkbase invitation update", with --event required.

PUT /api/v2/invitations/{invitation_id}/

```
spli splunkbase invitation replace <invitation_id> [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read them from a file; flags override them
      --event string        Your answer to the invitation (accept, revoke) (required)
  -h, --help[=true|false]   Show help for replace
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase invitation](spli_splunkbase_invitation.md)	 - Invite users to an app and answer invitations

