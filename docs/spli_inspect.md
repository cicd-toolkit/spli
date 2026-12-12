## spli inspect

Validate an app package with AppInspect

### Synopsis

Send an app package to the Splunk AppInspect API, wait for the validation to
finish and save its report as AppInspect_response.html in the current directory.

A validation without failures succeeds. One with failures succeeds only if the
failed checks are exactly those listed, as top-level keys, in the file
.appinspect_api.expect.yaml of the current directory.

The splunk.com account comes from --username and --password, else from the
environment variables SPLUNKBASE_USERNAME and SPLUNKBASE_PASSWORD, else from the
config file ("spli splunkbase setup"), else it is asked for.

```
spli inspect [flags]
```

### Examples

```
  spli inspect --app my_app-1.0.0.tgz
  spli inspect --app my_app-1.0.0.tgz --included-tags cloud --excluded-tags deprecated
  spli inspect --app my_app-1.0.0.tgz --username me --password ...
```

### Options

```
  -a, --app string             Path to the app package file (required)
  -e, --excluded-tags string   Tags of the checks to skip, separated by commas
  -h, --help[=true|false]      Show help for inspect
  -i, --included-tags string   Tags of the checks to run, separated by commas
  -p, --password string        Password on splunk.com (default: SPLUNKBASE_PASSWORD, else the config)
  -u, --username string        Username on splunk.com (default: SPLUNKBASE_USERNAME, else the config)
  -v, --verbose[=true|false]   Prefix each progress message with INFO:
```

### SEE ALSO

* [spli](spli.md)	 - Command-line tool for Splunk, Splunkbase and AppInspect

