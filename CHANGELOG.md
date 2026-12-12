# Changelog

All notable changes are documented in this file


## 2.2.0

- `spli completion bash|zsh|fish|powershell` prints a shell completion script. Tab completes commands and flags, and also profiles, the apps installed on the instance, app package files and the choices of Splunkbase flags
- Homebrew: `brew tap cicd-toolkit/spli https://github.com/cicd-toolkit/spli`, then `brew install spli`; the shell completions are installed with it
- Fixed: `app list` returned only the first 30 apps
- Help reviewed: every command has a short description that tells it apart from its neighbours, a longer one written for the command line rather than the API, and examples where they help; every flag is described

## 2.1.0

- `SPLUNKBASE_USERNAME` and `SPLUNKBASE_PASSWORD` set the splunk.com account of `splunkbase` and `inspect`, taking priority over the one stored in the config file
- `SPLUNKBASE_COOKIE` and `SPLUNKBASE_URL` likewise; the `SPLUNK_SPLUNKBASE_*` names keep working
- `splunkbase upload <app_id> <package>` uploads a package for an app and waits for its validation
- `splunkbase upload` and `splunkbase app submit` accept the current Splunk Developer Agreement for the app by default, unless it is accepted already; `--accept-agreement=false` skips it
- Fixed: every Splunkbase call that changes something was rejected with `403 Unable to process the request`
- Fixed: `splunkbase screenshot` commands never logged in, so they failed for apps that are not published
- Splunkbase errors reported under `errors` are printed as a sentence instead of raw JSON
- Built with Go 1.27.5

## 2.0.0

Rewrite of the internals. Commands, flags and `~/.spli/config` stay compatible;
the changes below are the ones a script could notice.

- a failed call now exits with an error and Splunk's message instead of printing the error body and exiting 0
- results are printed on stdout (some commands used stderr), each followed by a newline
- `app upload` reports whether Splunk accepted the package; new `--upgrade` flag to overwrite an installed app
- `bump`, `refresh` and `app upload` print their result without the HTTP debug output
- `messsage` is now `messages` (`messsage`, `message` and `msg` remain as aliases)
- `configure` honours its flags; `profile` without argument lists the profiles
- `--jsonpath` on the `app` and `restart` commands
- `splunkbase`: one command per endpoint of the Splunkbase v2 API; `search` uses it, as the v3 suggestions API it called is gone
- new `inspect` command: AppInspect API validation of an app package
- `splunkbase setup` credentials are now found by the commands that need them
- `~/.spli/config` is written with owner-only permissions and no longer created or rewritten by read-only commands
- `update` verifies GitHub's TLS certificate
- `docs --path` defaults to `docs` instead of `/tmp`
- Go 1.26, dependencies updated; `resty`, `helm`, `x/crypto`, `yaml.v2` and `semver` dropped
- unit tests run without a Splunk instance; integration tests run when `SPLUNK_VERSION` is set

## 1.0.12

- update unittest with multiple version

## 1.0.11

- add messages command

## 1.0.10

- add env override
    SPLUNK_ACTIVE_PROFILE
    SPLUNK_HOST
    SPLUNK_ADMIN_PORT
    SPLUNK_WEB_PORT
    SPLUNK_PROTOCOL
    SPLUNK_USERNAME
    SPLUNK_PASSWORD

## 1.0.9

- cleanup docs

## 1.0.8

- restructure creds file using `~/.spli/config` in ini format
- rename `setup` to `configure`

## 1.0.7

- fix `update`

## 1.0.6

- new subcommand `docs`

## 1.0.5

- fix wrong url
- draft of `splunkbase`
- add `config_manager`

## 1.0.4

- suppress curl output on install

## 1.0.3

- new subcommand `update`

## 1.0.2

- new subcommand `version`
- rescture host,port,proto

## 1.0.1

- rename `version` in `serverinfo`
- chanage distro name from `mac` to `darwin`
- new approach for `--version`

## 1.0.0

- first release

## 0.0.2

- update


## 0.0.1

- Initial Commit
