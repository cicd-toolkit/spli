# Splunk CLI

`spli` is a command-line tool to work with a Splunk instance, with Splunkbase
and with AppInspect.

## Install

With [Homebrew](https://brew.sh), on macOS or Linux:

```
brew tap cicd-toolkit/spli https://github.com/cicd-toolkit/spli
brew trust cicd-toolkit/spli      # Homebrew 7 and later: allow this tap
brew install spli
```

This builds spli from the released source, which takes a moment the first
time because Homebrew fetches Go for it, and installs the shell completions.
`brew upgrade spli` moves to a newer release.

Or download the released binary:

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
| `spli appinspect` | Validate an app package with the AppInspect API |
| `spli splunkbase ...` | Search, inspect and publish apps on Splunkbase |

Commands that return JSON take `--jsonpath`, a [gjson path](https://github.com/tidwall/gjson/blob/master/SYNTAX.md)
selecting what to print:

```
$ spli serverinfo --jsonpath entry.0.content.version
9.3.0
```

The full reference is in [docs](./docs/spli.md).

## Shell completion

`spli completion <shell>` prints a completion script for bash, zsh, fish or
PowerShell. Install it once, then start a new shell:

```
$ spli completion zsh > "${fpath[1]}/_spli"                             # zsh
$ spli completion bash > "$(brew --prefix)/etc/bash_completion.d/spli"  # bash on macOS
$ spli completion bash | sudo tee /etc/bash_completion.d/spli           # bash on Linux
$ spli completion fish > ~/.config/fish/completions/spli.fish           # fish
```

bash needs the `bash-completion` package. `spli completion <shell> --help` has
the details for each shell, including how to load it in the current session.

Tab completes commands and flags, and the values spli knows:

```
$ spli profile <Tab>                              # dev  prod
$ spli app info <Tab>                             # the apps installed on the instance
$ spli app upload <Tab>                           # .tgz, .tar.gz, .spl and .zip files
$ spli sb app stats 1234 --chart-type <Tab>       # bar  donut
```

Completing an installed app asks the instance of the active profile, and
offers nothing if it does not answer within three seconds.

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

To publish a package, upload it to an app you own; the command waits for
Splunkbase to validate it and fails if the package is rejected:

```
$ spli sb app create --draft --name "My App" --jsonpath id
10886
$ spli sb upload 10886 my_app-1.0.0.tgz
Accepted the Splunk Developer Agreement 1.2 for app 10886
Uploaded package 70546, waiting for its validation...
{
  "result": "Pass",
  "details": {}
}
```

Splunkbase only publishes apps whose owner accepted the
[Splunk Developer Agreement](https://www.splunk.com/en_us/legal/splunk-developer-agreement.html),
so `upload` and `app submit` accept its current version for the app, in your
name, unless the app accepted it already. `spli sb agreement get` prints the
agreement; pass `--accept-agreement=false` to leave it unaccepted.

Public endpoints work anonymously. The others, and `spli appinspect`, need your
splunk.com account. It is taken from the environment, else from the config
file:

```
$ export SPLUNKBASE_USERNAME=me SPLUNKBASE_PASSWORD=...   # e.g. in CI
$ spli splunkbase setup                                   # or store it in ~/.spli/config
```

The environment variables take priority over the stored account. The session
a login opens is kept for about twelve hours in
`~/.spli/splunkbase-session.json`, so that only the first command logs in;
`spli splunkbase logout` forgets it.

`spli sb publish` does a whole publication as a file describes it:

```yaml
# splunkbase.yaml
name: My App                  # the app of your account with this name; created as a draft if there is none
app_type: addon
categories: [9]
license_name: Apache License Version 2.0
license_url: https://www.apache.org/licenses/LICENSE-2.0.html
description: What the app does, in 22 characters or more.
release:
  release_notes: First release.
  product_versions: ["10.4"]
```

```
$ spli sb publish my_app-1.0.0.tgz
Created the draft app 10895, "My App"
Accepted the Splunk Developer Agreement 1.2 for app 10895
Uploaded package 70552, waiting for its validation
The package passed validation and is release 126421
Set the listing details: app_type, categories, description, license_name, license_url
Set the release details: product_versions, release_notes
Submitted app 10895 for publication
```

A submitted app can no longer be deleted, only archived: `--submit=false`
stops before that step and lists the fields the draft still needs.

## AppInspect

`spli appinspect` sends an app package to the
[AppInspect API](https://dev.splunk.com/enterprise/reference/appinspect/appinspectapiepref),
waits for the validation and saves the HTML report. The outcome is printed as
JSON, the progress goes to the standard error:

```
$ spli appinspect --app my_app-1.0.0.tgz --included-tags cloud
Logged in to splunk.com as me
Submitted my_app-1.0.0.tgz for validation, request 3b345d37-494e-47e0-99b8-aaf421c276b6
Validation finished: 0 errors, 0 failures, 1 warnings, 0 manual checks, 0 future failures; 72 passed, 179 not applicable, 1 skipped
HTML report saved to AppInspect_response.html
{
  "request_id": "3b345d37-494e-47e0-99b8-aaf421c276b6",
  "status": "SUCCESS",
  "info": {
    "error": 0,
    "failure": 0,
    ...
  }
}
```

The command fails when a check ends in an error or a failure, unless the
checks that failed are exactly the keys of `.appinspect_api.expect.yaml`:

```yaml
check_version_is_valid_semver: the version is set at build time
```

It was called `spli inspect` before 2.3; that name still works.

## GitHub Actions

spli needs no config file in a workflow: it reads the accounts from the
environment. Store them as
[secrets](https://docs.github.com/en/actions/security-for-github-actions/security-guides/using-secrets-in-github-actions)
of the repository, here `SPLUNKBASE_USERNAME` and `SPLUNKBASE_PASSWORD`.

This workflow validates the app with AppInspect on every pull request, keeps
the HTML report, and publishes the package on Splunkbase when a tag is pushed:

```yaml
# .github/workflows/app.yml
name: app
on:
  pull_request:
  push:
    tags: ["*"]

jobs:
  app:
    runs-on: ubuntu-latest
    env:
      SPLUNKBASE_USERNAME: ${{ secrets.SPLUNKBASE_USERNAME }}
      SPLUNKBASE_PASSWORD: ${{ secrets.SPLUNKBASE_PASSWORD }}
    steps:
      - uses: actions/checkout@v7

      - name: Install spli
        run: curl -sSL https://raw.githubusercontent.com/cicd-toolkit/spli/master/scripts/install | bash

      - name: Package the app
        run: tar -czf my_app.tgz my_app

      - name: Validate with AppInspect
        run: spli appinspect --app my_app.tgz --included-tags cloud

      - name: Keep the AppInspect report
        if: always()
        uses: actions/upload-artifact@v7
        with:
          name: appinspect-report
          path: AppInspect_response.html
          if-no-files-found: ignore

      - name: Publish on Splunkbase
        if: github.ref_type == 'tag'
        run: spli splunkbase publish my_app.tgz
```

The install script puts the latest release for the runner's system and
architecture, Linux or macOS, in `/usr/local/bin`.

`spli appinspect` exits with an error when a check fails that
`.appinspect_api.expect.yaml` does not list, which fails the job. `spli
splunkbase publish` reads `splunkbase.yaml` from the repository; it submits an
app that is still a draft, which cannot be undone, so pass `--submit=false`
until the listing is ready.

The progress goes to the standard error and the result to the standard output,
so a step can hand a value to the following ones:

```yaml
      - name: Publish on Splunkbase
        id: publish
        run: echo "release=$(spli splunkbase publish my_app.tgz --jsonpath release)" >> "$GITHUB_OUTPUT"
      - run: echo "Published release ${{ steps.publish.outputs.release }}"
```

Secrets are not passed to workflows that run for a pull request from a fork,
so the AppInspect step fails there for lack of an account.

To install the package on a Splunk instance the runner can reach, set the
instance the same way:

```yaml
      - name: Install the app on Splunk
        env:
          SPLUNK_HOST: splunk.example.com
          SPLUNK_PROTOCOL: https
          SPLUNK_USERNAME: ${{ secrets.SPLUNK_USERNAME }}
          SPLUNK_PASSWORD: ${{ secrets.SPLUNK_PASSWORD }}
        run: spli app upload my_app.tgz --upgrade
```

## Development

```
make build     # build ./spli
make test      # unit tests
make lint      # golangci-lint
make vuln      # govulncheck
make docs      # regenerate ./docs from the commands
```

A pull request releases when the first heading of `CHANGELOG.md` is a version
that has no tag yet; `Formula/spli.rb` must name the same version. Merging one
that leaves the version alone releases nothing.

The integration tests run against a real Splunk. Start one, configure it, and
name its version:

```
$ docker run -d -p 8000:8000 -p 8089:8089 -e SPLUNK_START_ARGS=--accept-license \
    -e SPLUNK_PASSWORD=Admin-1234 splunk/splunk:9.3.0 start
$ spli configure
$ SPLUNK_VERSION=9.3.0 make test
```
