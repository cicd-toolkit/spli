## spli messages

Show the system messages

### Synopsis

Print the system messages that Splunk Web shows in its Messages menu, such as a
pending restart.

For example, their severities alone:

  spli messages --jsonpath "entry.#.content.severity|@pretty"

```
spli messages [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for messages
      --jsonpath string     Part of the output to print, as a gjson path (default "entry.#.content|@pretty")
```

### SEE ALSO

* [spli](spli.md)	 - Command-line tool for Splunk, Splunkbase and AppInspect

