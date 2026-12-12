## spli splunkbase app create

Create a new app

### Synopsis

Create a new app. Supports two modes via the draft form field: draft creation (a lightweight placeholder completed later via /submit) or the legacy full app upload flow, which takes a package file, validates it asynchronously, and returns a package_id to poll for validation status.

POST /api/v2/apps/

```
spli splunkbase app create [flags]
```

### Options

```
      --access string                          Whether the app is unrestricted or requires an entitlement to download (unrestricted, restricted)
      --app-type string                        Whether this listing is an app, add-on, or connector. connector is only valid for SOAR apps (app, addon, connector)
      --categories ints                        IDs of the categories the app belongs to, at most two
      --contact-email string                   The support contact email shown on the listing
      --contact-notes-source string            Markdown-formatted support notes shown on the listing, up to 20,000 characters
      --contains-encrypted-code[=true|false]   Whether the app contains encrypted code
      --data string                            Body fields as a JSON object, or @file to read it from a file; flags override it
      --description string                     The full description shown on the app listing, 22 to 3,000 characters
      --display-editors[=true|false]           Whether the app's contributors are shown on the listing
      --documentation-source string            Markdown-formatted documentation details shown on the listing, up to 20,000 characters
      --draft[=true|false]                     Create a lightweight draft, completed later with submit
      --encrypted-code-questionnaire string    Answers to the encrypted code questionnaire (JSON)
  -h, --help[=true|false]                      help for create
      --inquiry-buttontext string              The label displayed on the access request button, up to 50 characters
      --inquiry-url string                     The URL users can visit to request access to this app
      --installation-source string             Markdown-formatted installation instructions shown on the listing, up to 20,000 characters
      --is-directory-listing[=true|false]      Whether this app is hosted outside Splunkbase
      --jsonpath string                        gjson path selecting what to print (default "@pretty")
      --license-name string                    The name of the app's license
      --license-url string                     The URL of the app's license
      --name string                            The app's display name, unique across apps
      --product string                         Name of the product the app is for, for example splunk or soar
      --repo-name string                       The name of the source repository linked to this app
      --repo-url string                        The URL of the source repository linked to this app
      --schedule-release string                When to publish the app
      --short-description string               A short summary shown on the app listing, up to 380 characters
      --support string                         The support level for this app (developer, not_supported)
      --troubleshooting-source string          Markdown-formatted troubleshooting information shown on the listing, up to 20,000 characters
      --video-link string                      The YouTube video ID of the video shown on the listing
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Splunkbase app API

