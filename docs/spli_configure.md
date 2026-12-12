## spli configure

Configure the host and account of a Splunk instance

### Synopsis

Store the host, ports and account of a Splunk instance in a profile of
~/.spli/config.

Each value is taken from its flag, else from its environment variable
(SPLUNK_HOST, SPLUNK_USERNAME, SPLUNK_PASSWORD, SPLUNK_ADMIN_PORT,
SPLUNK_WEB_PORT, SPLUNK_PROTOCOL), else asked for interactively.

The same variables override the stored profile whenever a command runs.

```
spli configure [flags]
```

### Examples

```
  spli configure
  spli configure --profile prod --host splunk.example.com --webproto https
```

### Options

```
      --adminport string    Management port of the instance (default "8089")
  -h, --help[=true|false]   Show help for configure
      --host string         Host name or address of the instance (default "localhost")
      --password string     Password of the account (default "admin")
  -p, --profile string      Profile to store the settings in (default: the active profile)
      --username string     Account to sign in with (default "admin")
      --webport string      Port of Splunk Web (default "8000")
      --webproto string     Protocol of Splunk Web, http or https (default "http")
```

### SEE ALSO

* [spli](spli.md)	 - Command-line tool for Splunk, Splunkbase and AppInspect

