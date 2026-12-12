#!/usr/bin/env bash
# Decides whether merging this pull request makes a release.
#
# The version is the first heading of CHANGELOG.md. A version that has no tag
# yet is a release: the workflow tags it and publishes it once the pull request
# is merged. A version that is already tagged is not, so a pull request that
# leaves the changelog's version alone merges without releasing anything.
#
# Sets IMAGEVERSION and RELEASE (true or false) for the following steps.

set -e

git config --global url."https://oauth2:$GITHUB_TOKEN@github.com".insteadOf https://github.com

git fetch --tags

CHANGELOG_VERSION="$(awk '/##/ {print $2; exit}' CHANGELOG.md)"
if [ -z "$CHANGELOG_VERSION" ]; then
  echo "Changelog version is empty, exiting."
  exit 1
fi

echo "Changelog version is $CHANGELOG_VERSION"

if ! [[ "$CHANGELOG_VERSION" =~ ^[v]*[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "Version $CHANGELOG_VERSION does not match expected format of MAJOR.MINOR.PATCH, exiting."
  exit 1
fi

# The Homebrew formula builds the tag it names, so it must name the version of
# the changelog: the one being released, or the latest one released.
FORMULA_VERSION="$(sed -n 's/.*tag: "\([^"]*\)".*/\1/p' Formula/spli.rb)"
if [ "$FORMULA_VERSION" != "$CHANGELOG_VERSION" ]; then
  echo "Formula/spli.rb builds tag '$FORMULA_VERSION' but the changelog names $CHANGELOG_VERSION, exiting."
  exit 1
fi

if git rev-parse --quiet --verify "refs/tags/$CHANGELOG_VERSION" > /dev/null; then
  RELEASE=false
  SUMMARY="Version $CHANGELOG_VERSION is already released: merging this pull request releases nothing. To release, add a new version at the top of CHANGELOG.md and name it in Formula/spli.rb."
else
  RELEASE=true
  SUMMARY="Merging this pull request releases $CHANGELOG_VERSION."
fi

echo "$SUMMARY"
echo "$SUMMARY" >> "${GITHUB_STEP_SUMMARY:-/dev/null}"
echo "IMAGEVERSION=$CHANGELOG_VERSION" >> "$GITHUB_ENV"
echo "RELEASE=$RELEASE" >> "$GITHUB_ENV"
