## spli splunkbase invitation list

List access invitations and grants

### Synopsis

List access invitations and grants. With app_id (app editors only): the people invited to the app and those who have accepted. The app owner is not listed. Without app_id: your own pending invitations. Each item's event is create for a pending invitation and accept for an accepted one; revoked access is not listed. Use search to find someone by name, email or username.

GET /api/v2/invitations/

```
spli splunkbase invitation list [flags]
```

### Options

```
      --app-id int          Numeric ID of the app whose invitations and grants to list
      --event string        A type of event (accept)
  -h, --help[=true|false]   help for list
      --jsonpath string     gjson path selecting what to print (default "@pretty")
      --limit int           Number of results to return per page
      --page int            A page number within the paginated result set
      --role string         Only return invitations and grants for this role (DOWNLOADER, EDITOR)
      --search string       Return only items whose invitee matches the search text
```

### SEE ALSO

* [spli splunkbase invitation](spli_splunkbase_invitation.md)	 - Splunkbase invitation API

