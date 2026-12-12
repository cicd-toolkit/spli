## spli splunkbase setup

Store the Splunkbase account

### Synopsis

Store the splunk.com username and password used for Splunkbase and AppInspect
in ~/.spli/config.

The environment variables SPLUNKBASE_USERNAME and SPLUNKBASE_PASSWORD take
priority over the stored account, so nothing needs storing where they are set.

```
spli splunkbase setup [flags]
```

### Options

```
  -h, --help[=true|false]   help for setup
  -p, --password string     Password for login
  -n, --username string     Username for login
```

### SEE ALSO

* [spli splunkbase](spli_splunkbase.md)	 - Work with Splunkbase

