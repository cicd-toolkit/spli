package splunkbase

// accessEndpoints mirrors the Users & Access: profile, invitations and ownership transfers.
var accessEndpoints = []Endpoint{
	{
		Group: "invitation", Name: "list",
		Method: "GET", Path: "/invitations/", Auth: true,
		Summary:     "List access invitations and grants",
		Description: "List access invitations and grants. With app_id (app editors only): the people invited to the app and those who have accepted. The app owner is not listed. Without app_id: your own pending invitations. Each item's event is create for a pending invitation and accept for an accepted one; revoked access is not listed. Use search to find someone by name, email or username.",
		Query: []Param{
			{Name: "app_id", Type: Int, Help: "Numeric ID of the app whose invitations and grants to list"},
			{Name: "event", Type: String, Enum: []string{"accept"}, Help: "A type of event"},
			{Name: "limit", Type: Int, Help: "Number of results to return per page"},
			{Name: "page", Type: Int, Help: "A page number within the paginated result set"},
			{Name: "role", Type: String, Enum: []string{"DOWNLOADER", "EDITOR"}, Help: "Only return invitations and grants for this role"},
			{Name: "search", Type: String, Help: "Return only items whose invitee matches the search text"},
		},
	},
	{
		Group: "invitation", Name: "create",
		Method: "POST", Path: "/invitations/", Auth: true,
		Summary:     "Invite a user to an app as an EDITOR or DOWNLOADER",
		Description: "Invite a user to an app as an EDITOR or DOWNLOADER. Restricted to editors of the app. Send the invitee's username as target, the app's numeric ID as app and the role. The invitation stays pending until the invitee accepts it with PATCH /api/v2/invitations/{invitation_id}/",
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
		Summary:     "Respond to an invitation or end access",
		Description: "Respond to an invitation or end access. Send event as: accept - accept your own pending invitation. Only the invited user can do this.revoke - decline a pending invitation or give up access you accepted (the invited user), or withdraw an invitation or access you granted (an editor of the app).event is the only property that can be changed. A change applies to the invitation's current state: if it has already been accepted or revoked since you fetched it, the request fails.",
		Encoding:    JSONBody,
		Body: []Param{
			{Name: "event", Type: String, Required: true, Enum: []string{"create", "accept", "revoke"}, Help: "Your response to the invitation: accept or revoke. create is not accepted"},
		},
	},
	{
		Group: "invitation", Name: "update",
		Method: "PATCH", Path: "/invitations/{invitation_id}/", Auth: true,
		Summary:     "Respond to an invitation or end access",
		Description: "Respond to an invitation or end access. Send event as: accept - accept your own pending invitation. Only the invited user can do this.revoke - decline a pending invitation or give up access you accepted (the invited user), or withdraw an invitation or access you granted (an editor of the app).event is the only property that can be changed. A change applies to the invitation's current state: if it has already been accepted or revoked since you fetched it, the request fails.",
		Encoding:    JSONBody,
		Body: []Param{
			{Name: "event", Type: String, Enum: []string{"create", "accept", "revoke"}, Help: "Your response to the invitation: accept or revoke. create is not accepted"},
		},
	},
	{
		Group: "owner-transfer", Name: "list",
		Method: "GET", Path: "/owner_transfers/", Auth: true,
		Summary:     "List app-ownership transfer requests addressed to you, one per app, in their latest state. event is create while a request is pending, accept once it was accepted and cancel if it was declined or withdrawn",
		Description: "List app-ownership transfer requests addressed to you, one per app, in their latest state. event is create while a request is pending, accept once it was accepted and cancel if it was declined or withdrawn. To start a transfer, the app owner sends the new owner's username as created_by to PATCH /api/v2/apps/{app_id}/owner_update/; ownership changes only when that user accepts.",
		Query: []Param{
			{Name: "limit", Type: Int, Help: "Number of results to return per page"},
			{Name: "page", Type: Int, Help: "A page number within the paginated result set"},
		},
	},
	{
		Group: "owner-transfer", Name: "replace",
		Method: "PUT", Path: "/owner_transfers/{owner_transfer_id}/", Auth: true,
		Summary:     "Respond to an app-ownership transfer request",
		Description: "Respond to an app-ownership transfer request. Send event as: accept - accept the transfer. Only the user it is addressed to can do this. You become the app's owner, and the previous owner becomes an editor.cancel - decline the request (the user it is addressed to) or withdraw it (the app's owner).Only pending requests can be changed; responding to one that was already accepted or cancelled fails. The app owner can find a pending request's ID in pending_owner_transfer_event in the app details.",
		Encoding:    JSONBody,
		Body: []Param{
			{Name: "event", Type: String, Required: true, Enum: []string{"create", "cancel", "accept"}, Help: "Your response to the request: accept or cancel. create is not accepted"},
		},
	},
	{
		Group: "owner-transfer", Name: "update",
		Method: "PATCH", Path: "/owner_transfers/{owner_transfer_id}/", Auth: true,
		Summary:     "Respond to an app-ownership transfer request",
		Description: "Respond to an app-ownership transfer request. Send event as: accept - accept the transfer. Only the user it is addressed to can do this. You become the app's owner, and the previous owner becomes an editor.cancel - decline the request (the user it is addressed to) or withdraw it (the app's owner).Only pending requests can be changed; responding to one that was already accepted or cancelled fails. The app owner can find a pending request's ID in pending_owner_transfer_event in the app details.",
		Encoding:    JSONBody,
		Body: []Param{
			{Name: "event", Type: String, Enum: []string{"create", "cancel", "accept"}, Help: "Your response to the request: accept or cancel. create is not accepted"},
		},
	},
	{
		Group: "", Name: "whoami",
		Method: "GET", Path: "/whoami/", Auth: true,
		Summary: "Get details for the authenticated current user",
	},
}
