## spli splunkbase upload

Upload a package for an app and wait for its validation

### Synopsis

Upload an app package as a new package of an app, then wait until Splunkbase
has validated it. A package that passes becomes a release of the app.

The app must exist; "splunkbase app create --draft" creates one. This runs
"presigned-url", the upload to the storage it names, "app upload" and
"package validation" in one go.

The validation result is printed. The command fails if the package is rejected.

Splunkbase only publishes apps whose owner accepted the Splunk Developer
Agreement, so the current version is accepted for the app first, in your name,
unless the app accepted it already. "splunkbase agreement get" prints the
agreement; --accept-agreement=false leaves it unaccepted.

```
spli splunkbase upload <app_id> <package> [flags]
```

### Examples

```
  spli splunkbase app create --draft --name "My App" --jsonpath id
  spli splunkbase upload 1234 my_app-1.0.0.tgz
```

### Options

```
      --accept-agreement[=true|false]   accept the current Splunk Developer Agreement for the app, unless it has been accepted already (default true)
  -h, --help[=true|false]               help for upload
      --jsonpath string                 gjson path selecting what to print (default "@pretty")
      --no-wait[=true|false]            print the package ID without waiting for the validation
```

### SEE ALSO

* [spli splunkbase](spli_splunkbase.md)	 - Work with Splunkbase

