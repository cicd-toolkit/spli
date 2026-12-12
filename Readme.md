# Splunk CLI

`spli` is a command-line tool to work with a Splunk instance, with Splunkbase
and with AppInspect.

## Install

```
curl -sSL https://raw.githubusercontent.com/cicd-toolkit/spli/master/scripts/install | bash
```

`spli update` tells you when a newer version is available.

## Quick start

```
$ spli configure
Host [default localhost]: splunk.example.com
Username [default admin]:
Password [default admin]:
admin port [default 8089]:
web port [default 8000]:
protocol [default http]:
Done

$ spli app list
[
  "alert_logevent",
  "alert_webhook",
  "search",
  ...
]
```

## Commands

| Command | What it does |
|---|---|
| `spli configure`, `spli profile` | Store an instance and its account in a profile; switch profiles |
| `spli app list\|info\|create\|delete\|upload` | Manage the apps installed on the instance |
| `spli serverinfo`, `spli server_roles`, `spli messages` | Inspect the instance |
| `spli restart`, `spli restartui`, `spli refresh`, `spli bump` | Restart or reload the instance |
| `spli inspect` | Validate an app package with the AppInspect API |
| `spli splunkbase ...` | Search, inspect and publish apps on Splunkbase |

Commands that return JSON take `--jsonpath`, a [gjson path](https://github.com/tidwall/gjson/blob/master/SYNTAX.md)
selecting what to print:

```
$ spli serverinfo --jsonpath entry.0.content.version
9.3.0
```

The full reference is in [docs](./docs/spli.md).

## Configuration

Settings live in `~/.spli/config`, an INI file with one section per profile:

```ini
active_profile = prod

[prod]
host       = splunk.example.com
admin_port = 8089
web_port   = 8000
protocol   = https
username   = admin
password   = ...
```

A non-empty environment variable `SPLUNK_<KEY>` overrides the file:
`SPLUNK_ACTIVE_PROFILE`, `SPLUNK_HOST`, `SPLUNK_ADMIN_PORT`, `SPLUNK_WEB_PORT`,
`SPLUNK_PROTOCOL`, `SPLUNK_USERNAME`, `SPLUNK_PASSWORD`.

The instance's TLS certificate is not verified, because Splunk ships with a
self-signed one.

## Splunkbase

`spli splunkbase` (alias `sb`) has one command per endpoint of the
[Splunkbase v2 API](https://dev.splunk.com/enterprise/reference/splunkbase/api/).
Path parameters are arguments, query parameters and body fields are flags.

```
$ spli sb search aws
$ spli sb app list --query aws --limit 3 --jsonpath 'results.#.app_id'
$ spli sb info Splunk_TA_windows
$ spli sb release update my_app 1.0.0 --public=false --release-notes "Fixes"
$ spli sb release download my_app 1.0.0
```

Public endpoints work anonymously. For the others, store your splunk.com
account with `spli splunkbase setup`; `spli inspect` uses the same account.

## Development

```
make build     # build ./spli
make test      # unit tests
make lint      # golangci-lint
make docs      # regenerate ./docs from the commands
```

The integration tests run against a real Splunk. Start one, configure it, and
name its version:

```
$ docker run -d -p 8000:8000 -p 8089:8089 -e SPLUNK_START_ARGS=--accept-license \
    -e SPLUNK_PASSWORD=Admin-1234 splunk/splunk:9.3.0 start
$ spli configure
$ SPLUNK_VERSION=9.3.0 make test
```
