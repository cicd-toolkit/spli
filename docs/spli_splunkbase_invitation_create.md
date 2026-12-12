## spli splunkbase invitation create

Invite a user to an app as an EDITOR or DOWNLOADER

### Synopsis

Invite a user to an app as an EDITOR or DOWNLOADER. Restricted to editors of the app. Send the invitee's username as target, the app's numeric ID as app and the role. The invitation stays pending until the invitee accepts it with PATCH /api/v2/invitations/{invitation_id}/

POST /api/v2/invitations/

```
spli splunkbase invitation create [flags]
```

### Options

```
      --app int             Numeric ID of the app (required)
      --data string         Body fields as a JSON object, or @file to read it from a file; flags override it
  -h, --help[=true|false]   help for create
      --jsonpath string     gjson path selecting what to print (default "@pretty")
      --role string         Role the user is invited to or holds (EDITOR, DOWNLOADER) (required)
      --target string       Username of the user to invite
```

### SEE ALSO

* [spli splunkbase invitation](spli_splunkbase_invitation.md)	 - Splunkbase invitation API

