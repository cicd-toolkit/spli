package splunkbase

// agreementEndpoints mirrors the Agreements: app and developer agreements.
var agreementEndpoints = []Endpoint{
	{
		Group: "agreement", Name: "get",
		Method: "GET", Path: "/agreement/", Auth: false,
		Summary:     "Show the current Splunk Developer Agreement",
		Description: "Print the current Splunk Developer Agreement: its ID, its version and its text.",
	},
	{
		Group: "agreement", Name: "list",
		Method: "GET", Path: "/apps/{app_id}/agreements/", Auth: true,
		Summary:     "List the agreement versions an app's owner accepted",
		Description: "List the versions of the Splunk Developer Agreement that the app's owner has accepted, one entry per version.",
	},
	{
		Group: "agreement", Name: "accept",
		Method: "POST", Path: "/apps/{app_id}/agreements/{agreement_id}/accept/", Auth: true,
		Summary:     "Accept an app's Developer Agreement as yourself",
		Description: "Record your own acceptance of the Splunk Developer Agreement for an app. <agreement_id> is the ID that \"splunkbase agreement get\" prints.\n\nSubmitting an app needs the owner's acceptance instead: see \"splunkbase agreement owner-accept\".",
	},
	{
		Group: "agreement", Name: "owner-accept",
		Method: "POST", Path: "/apps/{app_id}/agreements/{agreement_id}/owner_accept/", Auth: true,
		Summary:     "Accept an app's Developer Agreement as its owner",
		Description: "Record the app owner's acceptance of the Splunk Developer Agreement, which Splunkbase requires before the app can be submitted. <agreement_id> is the ID that \"splunkbase agreement get\" prints.\n\n\"splunkbase upload\" and \"splunkbase app submit\" do this for you.",
	},
}
