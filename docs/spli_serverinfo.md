## spli serverinfo

Show the instance's server information

### Synopsis

Print the server/info entry of the instance: version, roles, license and
hardware.

For example, the version alone:

  spli serverinfo --jsonpath entry.0.content.version

```
spli serverinfo [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for serverinfo
      --jsonpath string     Part of the output to print, as a gjson path (default "@pretty")
```

### SEE ALSO

* [spli](spli.md)	 - Command-line tool for Splunk, Splunkbase and AppInspect

