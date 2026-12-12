## spli configure

Configure the host and account of a Splunk instance

### Synopsis

Store the host, ports and account of a Splunk instance in a profile of
~/.spli/config.

Each value is taken from its flag, else from its environment variable, else
asked for interactively.

```
spli configure [flags]
```

### Options

```
      --adminport string    admin port (default "8089")
  -h, --help[=true|false]   help for configure
      --host string         Host (default "localhost")
      --password string     Password (default "admin")
  -p, --profile string      profile to configure (default: the active profile)
      --username string     Username (default "admin")
      --webport string      web port (default "8000")
      --webproto string     protocol (default "http")
```

### SEE ALSO

* [spli](spli.md)	 - splunk cli

