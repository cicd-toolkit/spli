## spli inspect

Run Splunk AppInspect API validation

### Synopsis

Run Splunk AppInspect API validation on an app package.

This command submits an app package to the Splunk AppInspect API for validation,
waits for the results, and downloads the report. If failures are detected, it
compares them against expected failures in .appinspect_api.expect.yaml file.

The splunk.com account comes from --username and --password, else from the
environment variables SPLUNKBASE_USERNAME and SPLUNKBASE_PASSWORD, else from
the config file ("spli splunkbase setup"), else it is asked for.

```
spli inspect [flags]
```

### Examples

```
# Run AppInspect validation on an app
spli inspect --app myapp.tar.gz

# Run with specific tags
spli inspect --app myapp.tar.gz --included-tags cloud --excluded-tags deprecated

# Run with explicit credentials
spli inspect --app myapp.tar.gz --username myuser --password mypass
```

### Options

```
  -a, --app string             Path to the app package file (required)
  -e, --excluded-tags string   Tags to exclude from validation
  -h, --help[=true|false]      help for inspect
  -i, --included-tags string   Tags to include in validation
  -p, --password string        splunk.com password (default: SPLUNKBASE_PASSWORD, else the config)
  -u, --username string        splunk.com username (default: SPLUNKBASE_USERNAME, else the config)
  -v, --verbose[=true|false]   Enable verbose output
```

### SEE ALSO

* [spli](spli.md)	 - splunk cli

