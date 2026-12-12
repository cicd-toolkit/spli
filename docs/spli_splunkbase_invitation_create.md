## spli splunkbase invitation create

Invite a user to an app

### Synopsis

Invite the user named in --target to an app, as an EDITOR or a DOWNLOADER. Only
the app's editors can do this. The invitation is pending until that user accepts
it, with "splunkbase invitation update <id> --event accept".

The reply is empty: "splunkbase invitation list --app-id" shows the invitation
and its ID.

POST /api/v2/invitations/

```
spli splunkbase invitation create [flags]
```

### Options

```
      --app int             Numeric ID of the app (required)
      --data string         Body fields as a JSON object, or @file to read them from a file; flags override them
  -h, --help[=true|false]   Show help for create
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
      --role string         Role the user is invited to or holds (EDITOR, DOWNLOADER) (required)
      --target string       Username of the user to invite
```

### SEE ALSO

* [spli splunkbase invitation](spli_splunkbase_invitation.md)	 - Invite users to an app and answer invitations

