package splunkbase

// accessEndpoints mirrors the Users & Access: profile, invitations and ownership transfers.
var accessEndpoints = []Endpoint{
	{
		Group: "invitation", Name: "list",
		Method: "GET", Path: "/invitations/", Auth: true,
		Summary:     "List invitations to apps",
		Description: "With --app-id, list the people invited to an app and those who accepted; only the app's editors can do this, and the app's owner is not listed. Without it, list the invitations waiting for you.\n\nAn item's event is create while the invitation is pending and accept once it was accepted. Revoked access is not listed. --search finds someone by name, email or username.",
		Query: []Param{
			{Name: "app_id", Type: Int, Help: "Numeric ID of the app whose invitations and grants to list"},
			{Name: "event", Type: String, Enum: []string{"accept"}, Help: "Only list the invitations in this state"},
			{Name: "limit", Type: Int, Help: "Number of results to return per page"},
			{Name: "page", Type: Int, Help: "A page number within the paginated result set"},
			{Name: "role", Type: String, Enum: []string{"DOWNLOADER", "EDITOR"}, Help: "Only return invitations and grants for this role"},
			{Name: "search", Type: String, Help: "Return only items whose invitee matches the search text"},
		},
	},
	{
		Group: "invitation", Name: "create",
		Method: "POST", Path: "/invitations/", Auth: true,
		Summary:     "Invite a user to an app",
		Description: "Invite the user named in --target to an app, as an EDITOR or a DOWNLOADER. Only the app's editors can do this. The invitation is pending until that user accepts it, with \"splunkbase invitation update <id> --event accept\".\n\nThe reply is empty: \"splunkbase invitation list --app-id\" shows the invitation and its ID.",
		Encoding:    JSONBody,
		Body: []Param{
			{Name: "target", Type: String, Help: "Username of the user to invite"},
			{Name: "app", Type: Int, Required: true, Help: "Numeric ID of the app"},
			{Name: "role", Type: String, Required: true, Enum: []string{"EDITOR", "DOWNLOADER"}, Help: "Role the user is invited to or holds"},
		},
	},
	{
		Group: "invitation", Name: "replace",
		Method: "PUT", Path: "/invitations/{invitation_id}/", Auth: true,
		Summary:     "Accept or revoke an invitation, sent as PUT",
		Description: "The same as \"splunkbase invitation update\", with --event required.",
		Encoding:    JSONBody,
		Body: []Param{
			{Name: "event", Type: String, Required: true, Enum: []string{"accept", "revoke"}, Help: "Your answer to the invitation"},
		},
	},
	{
		Group: "invitation", Name: "update",
		Method: "PATCH", Path: "/invitations/{invitation_id}/", Auth: true,
		Summary:     "Accept or revoke an invitation",
		Description: "Answer an invitation, or end the access it gave, with --event:\n\n  accept  accept an invitation sent to you\n  revoke  decline it, or give up the access you accepted; as an editor of\n          the app, withdraw an invitation or the access you granted\n\nThe call fails if the invitation was accepted or revoked in the meantime.",
		Encoding:    JSONBody,
		Body: []Param{
			{Name: "event", Type: String, Enum: []string{"accept", "revoke"}, Help: "Your answer to the invitation"},
		},
	},
	{
		Group: "owner-transfer", Name: "list",
		Method: "GET", Path: "/owner_transfers/", Auth: true,
		Summary:     "List requests to take over an app",
		Description: "List the requests to transfer an app's ownership that are addressed to you, one per app, in their latest state: event is create while a request is pending, accept once it was accepted, and cancel if it was declined or withdrawn.\n\nAn owner starts a transfer with \"splunkbase app owner set\".",
		Query: []Param{
			{Name: "limit", Type: Int, Help: "Number of results to return per page"},
			{Name: "page", Type: Int, Help: "A page number within the paginated result set"},
		},
	},
	{
		Group: "owner-transfer", Name: "replace",
		Method: "PUT", Path: "/owner_transfers/{owner_transfer_id}/", Auth: true,
		Summary:     "Accept or cancel a request to take over an app, sent as PUT",
		Description: "The same as \"splunkbase owner-transfer update\", with --event required.",
		Encoding:    JSONBody,
		Body: []Param{
			{Name: "event", Type: String, Required: true, Enum: []string{"accept", "cancel"}, Help: "Your answer to the request"},
		},
	},
	{
		Group: "owner-transfer", Name: "update",
		Method: "PATCH", Path: "/owner_transfers/{owner_transfer_id}/", Auth: true,
		Summary:     "Accept or cancel a request to take over an app",
		Description: "Answer a request to transfer an app's ownership, with --event:\n\n  accept  take the app over; only the user it is offered to can do this,\n          and the previous owner becomes an editor\n  cancel  decline the request, or withdraw it as the app's owner\n\nOnly a pending request can be answered. \"splunkbase owner-transfer list\" shows the requests and their IDs.",
		Encoding:    JSONBody,
		Body: []Param{
			{Name: "event", Type: String, Enum: []string{"accept", "cancel"}, Help: "Your answer to the request"},
		},
	},
	{
		Group: "", Name: "whoami",
		Method: "GET", Path: "/whoami/", Auth: true,
		Summary:     "Show the account you are signed in with",
		Description: "Show the Splunkbase account the configured credentials belong to, with the apps it owns, edits and has in draft.",
	},
}
