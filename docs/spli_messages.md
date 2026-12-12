## spli messages

Show the system messages

### Synopsis

Print the system messages Splunk Web shows in its Messages menu.

Use --jsonpath to select part of the output:

  spli messages --jsonpath "entry.#.content.severity|@pretty"

```
spli messages [flags]
```

### Options

```
  -h, --help[=true|false]   help for messages
      --jsonpath string     gjson path selecting what to print (default "entry.#.content|@pretty")
```

### SEE ALSO

* [spli](spli.md)	 - splunk cli

