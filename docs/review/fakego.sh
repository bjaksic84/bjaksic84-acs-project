#!/bin/sh
# A stand-in for `go get` and `go mod tidy`, so apply's steps 6 to 8 and the
# rollback run offline (docs/REVIEWING.md, D-059). Install it as `go` in a
# directory of its own and put that first on PATH:
#
#   mkdir -p /tmp/fakego && cp docs/review/fakego.sh /tmp/fakego/go && chmod +x /tmp/fakego/go
#   PATH=/tmp/fakego:$PATH /tmp/fw apply admin
#
# `go get` appends a require line to go.mod and a line to go.sum (creating
# it), as the real one would; FAKE_GET_FAIL=1 makes it print 35 lines and
# fail after that. `go mod tidy` appends a comment to go.mod; FAKE_TIDY_FAIL=1
# makes it fail. Every other go command is the real one: verify commands such
# as `go build ./...` then fail on the fake require, which is still a failing
# verify command; use commands = ["true"] or ["false"] to choose.
here=$(cd "$(dirname "$0")" && pwd)
realgo=$(PATH=$(printf '%s' "$PATH" | tr ':' '\n' | grep -vx "$here" | paste -sd: -) command -v go)
case "$1" in
get)
  printf '\nrequire github.com/open-feature/go-sdk v1.20.0 // fake\n' >> go.mod
  echo "github.com/open-feature/go-sdk v1.20.0 h1:fake=" >> go.sum
  if [ -n "$FAKE_GET_FAIL" ]; then
    i=1; while [ $i -le 35 ]; do echo "get line $i"; i=$((i+1)); done
    exit 1
  fi
  exit 0;;
mod)
  if [ "$2" = tidy ]; then
    echo "// tidied" >> go.mod
    if [ -n "$FAKE_TIDY_FAIL" ]; then echo "fake: tidy failed"; exit 1; fi
    exit 0
  fi;;
esac
exec "$realgo" "$@"
