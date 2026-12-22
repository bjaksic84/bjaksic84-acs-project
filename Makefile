# flagwire. Run `make help` for the targets. The acceptance-suite targets
# (test, score, lock-*) live in tests/tests.mk, which is locked.
# Written for GNU Make 3.81 (macOS) as well as newer versions.

GO  ?= go
BIN ?= bin/flagwire

# The two e2e-glas scripts need a checkout of Glas v0.1.0 and are skipped without one. Every target
# finds it here by itself; a FLAGWIRE_GLAS_DIR set in the shell comes first (D-071).
GLAS_CHECKOUT     := /tmp/glas-v0.1.0
FLAGWIRE_GLAS_DIR ?= $(wildcard $(GLAS_CHECKOUT))
export FLAGWIRE_GLAS_DIR

include tests/tests.mk

.DEFAULT_GOAL := help

.PHONY: help build unit lint check fmt glas glas-note

## help: list the targets
help:
	@grep -h -E '^## ' Makefile tests/tests.mk | sed 's/^## /  /'

## build: build bin/flagwire from src/
build:
	@test -f src/go.mod || { echo "src/go.mod does not exist yet (slice S0 creates it)"; exit 1; }
	cd src && $(GO) build -o ../$(BIN) ./cmd/flagwire

## unit: flagwire's own unit tests (src/)
unit:
	@if [ -f src/go.mod ]; then cd src && $(GO) test -count=1 ./...; else echo "unit: no src/go.mod yet"; fi

## lint: gofmt and go vet on src/
lint:
	@if [ -f src/go.mod ]; then \
		out="$$(cd src && gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt: these files in src/ need formatting:"; echo "$$out"; exit 1; fi; \
		cd src && $(GO) vet ./...; \
	else echo "lint: no src/go.mod yet"; fi

## fmt: gofmt -w on src/
fmt:
	@if [ -f src/go.mod ]; then cd src && gofmt -w .; fi

## check: lint, unit tests, the test harness and the lock (run before every commit)
check: lint unit test-harness lock-verify

## glas: put Glas v0.1.0 in /tmp for the e2e-glas scripts (the owner runs it: the repository is private)
glas:
	@test -d $(GLAS_CHECKOUT) || git -c advice.detachedHead=false clone -q --branch v0.1.0 https://github.com/bjaksic84/glas.git $(GLAS_CHECKOUT)
	@if [ "$$(git -C $(GLAS_CHECKOUT) describe --tags 2>/dev/null)" = v0.1.0 ] && [ -z "$$(git -C $(GLAS_CHECKOUT) status --porcelain)" ]; then \
		echo "Glas v0.1.0 is in $(GLAS_CHECKOUT)"; \
	else echo "$(GLAS_CHECKOUT) is missing or isn't a clean v0.1.0 (macOS empties /tmp): delete it, then make glas"; exit 1; fi

# make score's table then says "skipped: 2", which isn't a regression.
score score-update: glas-note
glas-note:
	@test -d "$(FLAGWIRE_GLAS_DIR)" || echo "note: no Glas checkout, so the two e2e-glas scripts will be skipped (the owner: make glas)"
