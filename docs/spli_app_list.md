## spli app list

List the installed apps

### Synopsis

Print the names of the apps installed on the instance. --jsonpath selects other
details of them.

```
spli app list [flags]
```

### Examples

```
  spli app list
  spli app list --jsonpath 'entry.#.{name,version:content.version}'
```

### Options

```
  -h, --help[=true|false]   Show help for list
      --jsonpath string     Part of the output to print, as a gjson path (default "entry.#.name|@pretty")
```

### SEE ALSO

* [spli app](spli_app.md)	 - Manage the apps installed on the instance

