## spli app info

Show an installed app

### Synopsis

Print the details of an app installed on the instance: its version, label,
visibility and access rights.

```
spli app info <app> [flags]
```

### Examples

```
  spli app info search
  spli app info search --jsonpath entry.0.content.version
```

### Options

```
  -h, --help[=true|false]   Show help for info
      --jsonpath string     Part of the output to print, as a gjson path (default "entry|@pretty")
```

### SEE ALSO

* [spli app](spli_app.md)	 - Manage the apps installed on the instance

