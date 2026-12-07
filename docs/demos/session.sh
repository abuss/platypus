#!/bin/bash
repo=$(cd "$(dirname "$0")/../.." && pwd)
rm -rf /tmp/platypus-demo-config
"$repo/docs/demos/project.sh" || exit 1
cd /tmp/demo/foobar || exit 1
export BASH_SILENCE_DEPRECATION_WARNING=1 XDG_CONFIG_HOME=/tmp/platypus-demo-config PATH="$repo:$PATH" PS1='$ '
stty rows 36 cols 140
clear
exec bash --norc --noprofile
