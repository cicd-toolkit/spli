## spli splunkbase invitation update

Accept or revoke an invitation

### Synopsis

Answer an invitation, or end the access it gave, with --event:

  accept  accept an invitation sent to you
  revoke  decline it, or give up the access you accepted; as an editor of
          the app, withdraw an invitation or the access you granted

The call fails if the invitation was accepted or revoked in the meantime.

PATCH /api/v2/invitations/{invitation_id}/

```
spli splunkbase invitation update <invitation_id> [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read them from a file; flags override them
      --event string        Your answer to the invitation (accept, revoke)
  -h, --help[=true|false]   Show help for update
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli splunkbase invitation](spli_splunkbase_invitation.md)	 - Invite users to an app and answer invitations

