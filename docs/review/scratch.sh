#!/bin/sh
# Prepares a scratch copy of the repository for the reviewing model where
# proxy.golang.org is blocked (docs/REVIEWING.md): the real internal/load
# needs golang.org/x/tools, so it is swapped for a stand-in that parses and
# type-checks with the standard library, and go.mod is lowered to the Go at
# hand. Never run it in the repository itself.
#
# Usage: sh docs/review/scratch.sh <repo> <scratch dir> [commit]
set -eu
here=$(cd "$(dirname "$0")" && pwd)
repo=$1
dst=$2
rev=${3:-HEAD}
rm -rf "$dst"
git clone -q "$repo" "$dst"
cd "$dst"
git checkout -q "$rev"
cp "$here/load_standin.go.txt" src/internal/load/load.go
gover=$(go env GOVERSION | sed 's/^go\([0-9]*\.[0-9]*\).*/\1/')
sed -i.bak "s/^go 1\.[0-9.]*$/go $gover/; /golang.org\/x\/tools/d" src/go.mod
rm -f src/go.mod.bak src/go.sum
echo "scratch at $dst ($(git log --oneline -1)); in src/: GOTOOLCHAIN=local GOFLAGS=-mod=mod go test ./..."
