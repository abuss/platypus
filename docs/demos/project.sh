#!/bin/bash
# Builds the foobar example project the demos record, with a commit to diff
# against, one changed file and one new one.
repo=$(cd "$(dirname "$0")/../.." && pwd)
rm -rf /tmp/demo
mkdir -p /tmp/demo
cp -R "$repo/docs/demos/project" /tmp/demo/foobar
cd /tmp/demo/foobar || exit 1
mv gitignore .gitignore
export GIT_AUTHOR_NAME=demo GIT_AUTHOR_EMAIL=demo@example.com GIT_COMMITTER_NAME=demo GIT_COMMITTER_EMAIL=demo@example.com
git init -q -b main
git add . ':!todo.md'
git commit -q -m "foo greets, bar counts"
sed -i '' 's/"verbose": false/"verbose": true/' config.json
