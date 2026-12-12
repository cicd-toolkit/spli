## spli app delete

Delete an installed app

### Synopsis

Delete an app from the instance, after asking for confirmation. --yes skips the
question.

```
spli app delete <app> [flags]
```

### Examples

```
  spli app delete my_app
  spli app delete my_app --yes
```

### Options

```
  -h, --help[=true|false]   Show help for delete
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
      --yes[=true|false]    Delete without asking for confirmation
```

### SEE ALSO

* [spli app](spli_app.md)	 - Manage the apps installed on the instance

