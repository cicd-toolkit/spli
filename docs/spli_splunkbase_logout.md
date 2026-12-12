## spli splunkbase logout

Forget the stored Splunkbase session

### Synopsis

Remove the Splunkbase session that spli keeps between commands, in
~/.spli/splunkbase-session.json, so that the next command logs in again.

The session itself stays open on Splunkbase until it expires, about twelve hours
after the login: the API offers no way to end it. The account stored by "spli
splunkbase setup" is not touched.

```
spli splunkbase logout [flags]
```

### Options

```
  -h, --help[=true|false]   Show help for logout
```

### SEE ALSO

* [spli splunkbase](spli_splunkbase.md)	 - Search, edit and publish apps on Splunkbase

