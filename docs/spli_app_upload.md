## spli app upload

Install an app from a package file

### Synopsis

Install an app from a package file (.tgz, .tar.gz, .spl or .zip), like "Install
app from file" in Splunk Web. Splunk refuses an app that is already installed
unless --upgrade is given.

```
spli app upload <package> [flags]
```

### Examples

```
  spli app upload my_app-1.0.0.tgz
  spli app upload my_app-1.0.1.tgz --upgrade
```

### Options

```
  -h, --help[=true|false]      Show help for upload
      --upgrade[=true|false]   Overwrite the app if it is already installed
```

### SEE ALSO

* [spli app](spli_app.md)	 - Manage the apps installed on the instance

