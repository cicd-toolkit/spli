## spli splunkbase invitation replace

Respond to an invitation or end access

### Synopsis

Respond to an invitation or end access. Send event as: accept - accept your own pending invitation. Only the invited user can do this.revoke - decline a pending invitation or give up access you accepted (the invited user), or withdraw an invitation or access you granted (an editor of the app).event is the only property that can be changed. A change applies to the invitation's current state: if it has already been accepted or revoked since you fetched it, the request fails.

PUT /api/v2/invitations/{invitation_id}/

```
spli splunkbase invitation replace <invitation_id> [flags]
```

### Options

```
      --data string         Body fields as a JSON object, or @file to read it from a file; flags override it
      --event string        Your response to the invitation: accept or revoke. create is not accepted (create, accept, revoke) (required)
  -h, --help[=true|false]   help for replace
      --jsonpath string     gjson path selecting what to print (default "@pretty")
```

### SEE ALSO

* [spli splunkbase invitation](spli_splunkbase_invitation.md)	 - Splunkbase invitation API

