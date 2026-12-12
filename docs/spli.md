## spli

Command-line tool for Splunk, Splunkbase and AppInspect

### Synopsis

spli manages a Splunk instance, publishes apps on Splunkbase and validates them
with AppInspect.

"spli configure" stores the instance and its account. Commands that print JSON
take --jsonpath, a gjson path (https://github.com/tidwall/gjson) selecting what
to print.

```
spli [flags]
```

### Examples

```
  spli configure
  spli app list
  spli serverinfo --jsonpath entry.0.content.version
  spli splunkbase search aws
```

### Options

```
  -h, --help[=true|false]      Show help for spli
  -v, --version[=true|false]   Print the version of spli
```

### SEE ALSO

* [spli app](spli_app.md)	 - Manage the apps installed on the instance
* [spli appinspect](spli_appinspect.md)	 - Validate an app package with AppInspect
* [spli bump](spli_bump.md)	 - Make browsers reload Splunk Web's static files
* [spli completion](spli_completion.md)	 - Generate the autocompletion script for the specified shell
* [spli configure](spli_configure.md)	 - Configure the host and account of a Splunk instance
* [spli docs](spli_docs.md)	 - Generate the command reference in Markdown
* [spli messages](spli_messages.md)	 - Show the system messages
* [spli profile](spli_profile.md)	 - Show or set the active profile
* [spli refresh](spli_refresh.md)	 - Reload the configuration without a restart
* [spli restart](spli_restart.md)	 - Restart splunkd
* [spli restartui](spli_restartui.md)	 - Restart Splunk Web
* [spli server_roles](spli_server_roles.md)	 - Show the instance's server roles
* [spli serverinfo](spli_serverinfo.md)	 - Show the instance's server information
* [spli splunkbase](spli_splunkbase.md)	 - Search, edit and publish apps on Splunkbase
* [spli update](spli_update.md)	 - Check for a newer version of spli
* [spli version](spli_version.md)	 - Print the version of spli

