## spli splunkbase search

Search Splunkbase apps by name or description

### Synopsis

Search Splunkbase apps by name or description and print their names and IDs. `splunkbase app list` offers every filter.

```
spli splunkbase search <text> [flags]
```

### Options

```
  -h, --help[=true|false]   help for search
      --jsonpath string     gjson path selecting what to print (default "results.#.{name:app_name,app_id,id}|@pretty")
      --limit int           maximum number of apps to print (default 10)
```

### SEE ALSO

* [spli splunkbase](spli_splunkbase.md)	 - Work with Splunkbase

