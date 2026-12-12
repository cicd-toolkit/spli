package splunkbase

// agreementEndpoints mirrors the Agreements: app and developer agreements.
var agreementEndpoints = []Endpoint{
	{
		Group: "agreement", Name: "get",
		Method: "GET", Path: "/agreement/", Auth: false,
		Summary: "Retrieve the current Splunk Developer Agreement",
	},
	{
		Group: "agreement", Name: "list",
		Method: "GET", Path: "/apps/{app_id}/agreements/", Auth: true,
		Summary: "List an app's owner agreement acceptance history, one entry per accepted Splunk Developer Agreement version",
	},
	{
		Group: "agreement", Name: "accept",
		Method: "POST", Path: "/apps/{app_id}/agreements/{agreement_id}/accept/", Auth: true,
		Summary: "Record the current user's acceptance of an app's Splunk Developer Agreement",
	},
	{
		Group: "agreement", Name: "owner-accept",
		Method: "POST", Path: "/apps/{app_id}/agreements/{agreement_id}/owner_accept/", Auth: true,
		Summary:     "Record the app owner's acceptance of the Splunk Developer Agreement",
		Description: "Record the app owner's acceptance of the Splunk Developer Agreement. Required when submitting an app.",
	},
}
