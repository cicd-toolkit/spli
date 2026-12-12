## spli splunkbase search

Search Splunkbase apps by name or description

### Synopsis

Search the published apps by name or description and print their names and IDs,
the most relevant first. "splunkbase app list" offers every filter.

```
spli splunkbase search <text> [flags]
```

### Examples

```
  spli splunkbase search aws
  spli splunkbase search "windows add-on" --limit 3
```

### Options

```
  -h, --help[=true|false]   Show help for search
      --jsonpath string     Part of the output to print, as a gjson path (default "results.#.{name:app_name,app_id,id}|@pretty")
      --limit int           Maximum number of apps to print (default 10)
```

### SEE ALSO

* [spli splunkbase](spli_splunkbase.md)	 - Search, edit and publish apps on Splunkbase

