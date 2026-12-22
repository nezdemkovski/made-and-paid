#!/usr/bin/env bash
set -euo pipefail

if [[ $PWD != */tests/feature ]]; then
  exec "$@"
fi

workers=${FEATURE_WORKERS:-$(getconf _NPROCESSORS_ONLN)}
[[ $workers =~ ^[1-9][0-9]*$ ]] || exit 2

"$1" -test.list . | awk -v workers="$workers" '
  /^(Test|Example|Fuzz)/ {
    i = count++ % workers
    names[i] = names[i] (names[i] ? "|" : "") $0
  }
  END {
    if (!count) exit 1
    for (i in names) print "^(" names[i] ")$"
  }
' | xargs -P "$workers" -n 1 "$@" -test.run
