## spli appinspect

Validate an app package with AppInspect

### Synopsis

Send an app package to the Splunk AppInspect API, wait for the validation to
finish and save its report as an HTML page. The outcome is printed as JSON: the
number of checks that ended in an error, a failure, a warning and so on.
Progress goes to the standard error.

A validation without errors or failures succeeds. One with some succeeds only if
the checks that failed are exactly those listed, as top-level keys, in the
expect file:

  check_version_is_valid_semver: the version is set at build time
  check_kos_are_accessible:

AppInspect does not reject a tag it does not know: it then runs only a handful
of checks, so compare the numbers printed with what you expect.

The splunk.com account comes from --username and --password, else from the
environment variables SPLUNKBASE_USERNAME and SPLUNKBASE_PASSWORD, else from the
config file ("spli splunkbase setup"), else it is asked for.

```
spli appinspect [flags]
```

### Examples

```
  spli appinspect --app my_app-1.0.0.tgz
  spli appinspect --app my_app-1.0.0.tgz --included-tags cloud,private_app
  spli appinspect --app my_app-1.0.0.tgz --jsonpath info.failure
  spli appinspect --app my_app-1.0.0.tgz --html-report report.html --expect-file expect.yaml
```

### Options

```
  -a, --app string             Path to the app package file (required)
  -e, --excluded-tags string   Tags of the checks to skip, separated by commas
      --expect-file string     File listing the checks that are allowed to fail (default ".appinspect_api.expect.yaml")
  -h, --help[=true|false]      Show help for appinspect
      --html-report string     File to save the HTML report to (default "AppInspect_response.html")
  -i, --included-tags string   Tags of the checks to run, separated by commas
      --jsonpath string        Part of the output to print, as a gjson path (default "{request_id,status,info}|@pretty")
  -p, --password string        Password on splunk.com (default: SPLUNKBASE_PASSWORD, else the config)
  -u, --username string        Username on splunk.com (default: SPLUNKBASE_USERNAME, else the config)
  -v, --verbose[=true|false]   Report every step, such as each status check
```

### SEE ALSO

* [spli](spli.md)	 - Command-line tool for Splunk, Splunkbase and AppInspect

