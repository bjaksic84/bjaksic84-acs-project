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
rm -f src/go.mod.bak
# Keep go.sum's other hashes (BurntSushi/toml since S8): with GOPROXY=direct
# the module comes from GitHub and is checked against them, since the
# checksum database is blocked too.
grep -v '^golang.org/x/' src/go.sum > src/go.sum.new || true
mv src/go.sum.new src/go.sum
echo "scratch at $dst ($(git log --oneline -1)); in src/: GOPROXY=direct GOTOOLCHAIN=local GOFLAGS=-mod=mod go test ./..."
