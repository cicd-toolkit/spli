## spli splunkbase setup

Store the splunk.com account used for Splunkbase and AppInspect

### Synopsis

Store the splunk.com username and password used for Splunkbase and AppInspect in
~/.spli/config.

The environment variables SPLUNKBASE_USERNAME and SPLUNKBASE_PASSWORD take
priority over the stored account, so nothing needs storing where they are set.

The username and the password are asked for unless given as flags.

```
spli splunkbase setup [flags]
```

### Examples

```
  spli splunkbase setup
  spli splunkbase setup --username me --password ...
```

### Options

```
  -h, --help[=true|false]   Show help for setup
  -p, --password string     Password on splunk.com
  -n, --username string     Username on splunk.com
```

### SEE ALSO

* [spli splunkbase](spli_splunkbase.md)	 - Search, edit and publish apps on Splunkbase

