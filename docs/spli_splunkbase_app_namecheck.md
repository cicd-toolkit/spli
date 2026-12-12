## spli splunkbase app namecheck

Check whether an app name is free

### Synopsis

Check whether an app name is still free. Nothing is printed when it is; the
command fails when the name is taken.

GET /api/v2/apps/namecheck/

```
spli splunkbase app namecheck [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for namecheck
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
      --name string         App name to check (required)
```

### SEE ALSO

* [spli splunkbase app](spli_splunkbase_app.md)	 - Create, edit and publish apps

