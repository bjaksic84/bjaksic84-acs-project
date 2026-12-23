#!/usr/bin/env python3
"""Fills a file GOPROXY from GitHub, where proxy.golang.org is blocked (docs/REVIEWING.md, D-070).

Usage: python3 docs/review/modproxy.py [--glas] [DIR]        (DIR defaults to /tmp/gp)

go fetches github.com modules itself with GOPROXY=direct; the modules below have other import
paths, so each is cloned at its tag from its own GitHub repository and packed as the zip that the
go command expects. The go command then checks each against go.sum, so a wrong copy fails.
--glas adds what Glas v0.1.0 needs to build, vet and test. Standard library only.
"""
import argparse
import datetime as dt
import json
import os
import re
import subprocess
import tempfile
import zipfile

GO = "https://github.com/golang/"
# flagwire itself, then what `go mod tidy` needs after `go get` of go-sdk v1.20.0 and ofrep v0.1.7.
FLAGWIRE = [
    (GO + "tools", "golang.org/x/tools", "v0.53.0"),
    (GO + "mod", "golang.org/x/mod", "v0.43.0"),
    (GO + "sync", "golang.org/x/sync", "v0.25.0"),
    (GO + "text", "golang.org/x/text", "v0.43.0"),
    (GO + "sys", "golang.org/x/sys", "v0.50.0"),  # go-keyring's (S14), and yaml.v3 for `go mod tidy`
    ("https://github.com/go-yaml/yaml", "gopkg.in/yaml.v3", "v3.0.1"),
    ("https://github.com/uber-go/mock", "go.uber.org/mock", "v0.6.0"),
    ("https://github.com/uber-go/goleak", "go.uber.org/goleak", "v1.3.0"),
    ("https://github.com/yaml/go-yaml", "go.yaml.in/yaml/v3", "v3.0.5"),
]
GLAS = [
    (GO + "crypto", "golang.org/x/crypto", "v0.58.0"),
    (GO + "term", "golang.org/x/term", "v0.47.0"),
    (GO + "mod", "golang.org/x/mod", "v0.42.0"),
    (GO + "sync", "golang.org/x/sync", "v0.24.0"),
    (GO + "sys", "golang.org/x/sys", "v0.49.0"),
    (GO + "telemetry", "golang.org/x/telemetry", "v0.0.0-20261010193011-f71dc92da45e"),
    (GO + "tools", "golang.org/x/tools", "v0.52.0"),
    (GO + "vuln", "golang.org/x/vuln", "v1.9.0"),
    ("https://github.com/uber-go/atomic", "go.uber.org/atomic", "v1.12.0"),
    ("https://github.com/uber-go/multierr", "go.uber.org/multierr", "v1.11.0"),
    ("https://github.com/protocolbuffers/protobuf-go", "google.golang.org/protobuf", "v1.36.12"),
]


def git(*args):
    return subprocess.run(["git", "-c", "advice.detachedHead=false", *args], check=True,
                          capture_output=True, text=True).stdout


def add(proxy, url, module, version):
    out = os.path.join(proxy, re.sub("[A-Z]", lambda m: "!" + m[0].lower(), module), "@v")
    if os.path.exists(f"{out}/{version}.zip"):
        return
    with tempfile.TemporaryDirectory() as src:
        pseudo = re.search(r"-\d{14}-([0-9a-f]{12})$", version)
        if pseudo:
            git("clone", "-q", url, src)
            git("-C", src, "checkout", "-q", pseudo[1])
        else:
            git("clone", "-q", "--depth", "1", "--branch", version, url, src)
        files = git("-C", src, "ls-files", "-z").split("\0")[:-1]
        nested = {os.path.dirname(f) for f in files if os.path.basename(f) == "go.mod"} - {""}
        os.makedirs(out, exist_ok=True)
        when = dt.datetime.fromtimestamp(int(git("-C", src, "log", "-1", "--format=%ct")), dt.timezone.utc)
        with open(f"{out}/{version}.info", "w") as f:
            json.dump({"Version": version, "Time": when.strftime("%Y-%m-%dT%H:%M:%SZ")}, f)
        with open(f"{src}/go.mod", "rb") as mod, open(f"{out}/{version}.mod", "wb") as f:
            f.write(mod.read())
        with zipfile.ZipFile(f"{out}/{version}.zip", "w", zipfile.ZIP_DEFLATED) as z:
            for name in files:
                # A module's zip leaves out nested modules, vendored packages and symbolic links.
                inside = any(name.startswith(n + "/") for n in nested)
                if inside or "/vendor/" in "/" + name or os.path.islink(f"{src}/{name}"):
                    continue
                z.write(f"{src}/{name}", f"{module}@{version}/{name}")
    with open(f"{out}/list", "a") as f:
        f.write(version + "\n")
    print(module, version)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--glas", action="store_true")
    ap.add_argument("dir", nargs="?", default="/tmp/gp")
    args = ap.parse_args()
    for entry in FLAGWIRE + (GLAS if args.glas else []):
        add(args.dir, *entry)
    print(f"\nexport GOPROXY=file://{os.path.abspath(args.dir)},direct GONOSUMDB='*' GOTOOLCHAIN=local")


if __name__ == "__main__":
    main()
