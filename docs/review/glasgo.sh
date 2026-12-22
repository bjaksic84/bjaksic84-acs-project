#!/bin/sh
# A `go` for running apply and provider add on Glas where Glas's whole module graph can't be
# loaded (gopkg.in, modernc.org and others are blocked; docs/REVIEWING.md, D-070). Three commands
# are stood in for: `go get` of go-sdk and ofrep edits go.mod and adds their real go.sum lines,
# `go mod tidy` does nothing, and Glas's `go list -m ... all` prints go.mod's direct requirements,
# which is all its template keeps. Every other command, Glas's build, vet and tests included, is
# the real go. What this can't show: the real `go get` and `go mod tidy` on Glas.
#
# Install it as a GOROOT, since `go test` puts GOROOT/bin first on PATH, and run a compiled suite
# (after modproxy.py --glas and its export line):
#
#   sh docs/review/glasgo.sh --install /tmp/glasroot
#   cd tests && go test -c -o /tmp/acc.test .
#   GOROOT=/tmp/glasroot PATH=/tmp/glasroot/bin:$PATH FLAGWIRE_GLAS_DIR=/tmp/glas-v0.1.0 \
#     /tmp/acc.test -test.v -test.run TestAcceptance/e2e-glas
if [ "$1" = --install ]; then
  root=$(go env GOROOT) && mkdir -p "$2/bin" || exit 1
  for f in "$root"/*; do [ "$(basename "$f")" = bin ] || ln -sf "$f" "$2/"; done
  ln -sf "$root/bin/gofmt" "$2/bin/gofmt"
  ln -sf "$root/bin/go" "$2/bin/realgo"
  cp "$0" "$2/bin/go" && chmod +x "$2/bin/go"
  exit
fi
real=$(dirname "$0")/realgo
of=github.com/open-feature
case "$1 $2" in
"get $of/go-sdk@v1.20.0")
  "$real" mod edit -require="$2" && cat >> go.sum <<SUM
$of/go-sdk v1.20.0 h1:cQV15LaPAQi1bLEoR2KHlzVxm6UuEqrohJ7qXVq+ZAk=
$of/go-sdk v1.20.0/go.mod h1:lnLzUUPhw3J9gfj1utYmc7vXG9eM0apShLvr/rGAyCs=
SUM
  exit;;
"get $of/go-sdk-contrib/providers/ofrep@v0.1.7")
  "$real" mod edit -require="$2" && cat >> go.sum <<SUM
$of/go-sdk-contrib/providers/ofrep v0.1.7 h1:+w02ezTV6VpTkeUFD+w2j8T1sy4lNE0ogugTFkb4iGY=
$of/go-sdk-contrib/providers/ofrep v0.1.7/go.mod h1:9zHXbH1Y/dghye4s/PTqJbjMuM6ucHBpJ5zjjUvRuY0=
SUM
  exit;;
"mod tidy") exit 0;;
"list -m")
  case "$*" in *" all")
    "$real" mod edit -json | python3 -c 'import json, sys
for r in json.load(sys.stdin)["Require"]:
    if not r.get("Indirect"): print(r["Path"])'
    exit;;
  esac;;
esac
exec "$real" "$@"
