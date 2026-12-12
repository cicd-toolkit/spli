## spli splunkbase invitation list

List invitations to apps

### Synopsis

With --app-id, list the people invited to an app and those who accepted; only
the app's editors can do this, and the app's owner is not listed. Without it,
list the invitations waiting for you.

An item's event is create while the invitation is pending and accept once it was
accepted. Revoked access is not listed. --search finds someone by name, email or
username.

GET /api/v2/invitations/

```
spli splunkbase invitation list [flags]
```

### Options

```
      --app-id int          Numeric ID of the app whose invitations and grants to list
      --event string        Only list the invitations in this state (accept)
  -h, --help[=true|false]   Show help for list
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
      --limit int           Number of results to return per page
      --page int            A page number within the paginated result set
      --role string         Only return invitations and grants for this role (DOWNLOADER, EDITOR)
      --search string       Return only items whose invitee matches the search text
```

### SEE ALSO

* [spli splunkbase invitation](spli_splunkbase_invitation.md)	 - Invite users to an app and answer invitations

