package rewrite

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"go/parser"
	"go/token"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// TestGateJobCleanup gates one job of the worker fixture per file and
// checks both against their goldens (S11b, spec 6.5): the cleanup job in
// cmd/worker/main.go, bootstrapped, and the reports job in
// internal/jobs/reports.go, which has no context of its own.
func TestGateJobCleanup(t *testing.T) {
	const flagsPath = "example.com/worker/internal/flags"

	t.Run("cleanup in main", func(t *testing.T) {
		got := gateFixture(t, "worker", "cmd/worker/main.go", "cleanup", flagsPath,
			func(c scan.Candidate) bool {
				return c.Kind == "job" && c.Target == "jobs.Worker.Cleanup"
			})
		got, err := BootstrapMain(got, flagsPath, Pkg{})
		if err != nil {
			t.Fatalf("BootstrapMain: %v", err)
		}
		want := mustRead(t, filepath.Join(repoRoot, "tests", "golden", "worker-cleanup",
			"cmd", "worker", "main.go"))
		checkGolden(t, got, want)
	})

	t.Run("reports", func(t *testing.T) {
		got := gateFixture(t, "worker", "internal/jobs/reports.go", "reports", flagsPath,
			func(c scan.Candidate) bool {
				return c.Kind == "job" && c.Target == "jobs.Worker.Reports"
			})
		want := mustRead(t, filepath.Join(repoRoot, "tests", "golden", "worker-reports",
			"internal", "jobs", "reports.go"))
		checkGolden(t, got, want)
	})
}

const nestedJobMain = `package main

import "net/http"

func tick(int) {}

func h(w http.ResponseWriter, r *http.Request) {
	go tick(1)
}

func main() {
	go func() {
		http.HandleFunc("GET /in", h)
		go tick(2)
	}()
}
`

const nestedJobWant = `package main

import (
	"context"
	"example.com/m/flags"
	"net/http"
)

func tick(int) {}

func h(w http.ResponseWriter, r *http.Request) {
	if flags.Enabled(r.Context(), flags.Work, true) {
		go tick(1)
	}
}

func main() {
	if flags.Enabled(context.Background(), flags.Work, true) {
		go func() {
			http.HandleFunc("GET /in", flags.GateFunc(flags.Work, h))
			if flags.Enabled(context.Background(), flags.Work, true) {
				go tick(2)
			}
		}()
	}
}
`

// TestGateJobNested gates all four sites of one file in one call: two
// named jobs, an anonymous go func around a route, and the route itself
// (S11b, spec 6.5). The outer and inner go statements are both wrapped,
// and the context comes from the nearest enclosing function.
func TestGateJobNested(t *testing.T) {
	root := writeModule(t, map[string]string{
		"go.mod":  "module example.com/m\n\ngo 1.24\n",
		"main.go": nestedJobMain,
	})
	got := gateMain(t, root, "work", "example.com/m/flags")
	checkGolden(t, []byte(got), []byte(nestedJobWant))
}

// TestGateJobAgain runs gateJob over the already-gated cleanup main of the
// worker-cleanup golden, with candidates built by hand (a gated file
// can't be scanned in a unit test: the flags package is not there, the
// file would not type-check, and named jobs need types). The same key
// leaves the bytes alone (spec 6.5, Idempotence); anything else re-gates.
func TestGateJobAgain(t *testing.T) {
	base := string(mustRead(t, filepath.Join(repoRoot, "tests", "golden",
		"worker-cleanup", "cmd", "worker", "main.go")))
	baseN, err := normalizeGo([]byte(base))
	if err != nil {
		t.Fatalf("normalize base: %v", err)
	}

	const gatedIf = "if flags.Enabled(ctx, flags.Cleanup, true) {\n\t\tgo w.Cleanup(ctx)\n\t}"
	second := strings.Replace(base, gatedIf,
		"if ctx.Err() == nil {\n\t\tgo w.Cleanup(ctx)\n\t\tlog.Print(\"x\")\n\t}", 1)
	els := strings.Replace(base, gatedIf,
		"if ctx.Err() == nil {\n\t\tlog.Print(\"x\")\n\t} else {\n\t\tgo w.Cleanup(ctx)\n\t}", 1)
	falsy := strings.Replace(base, "flags.Cleanup, true)", "flags.Cleanup, false)", 1)

	tests := []struct {
		name      string
		text      string
		constName string
		same      bool
	}{
		{"same key", base, "Cleanup", true},
		{"other key", base, "Other", false},
		{"second statement", second, "Cleanup", false},
		{"else", els, "Cleanup", false},
		{"false", falsy, "Cleanup", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := gateAgain(tc.text, tc.constName)
			if err != nil {
				t.Fatalf("gateAgain: %v", err)
			}
			g, err := normalizeGo(got)
			if err != nil {
				t.Fatalf("normalize: %v", err)
			}
			if tc.same && g != baseN {
				t.Errorf("same key must leave the bytes alone:\n%s", diffStrings(baseN, g))
			}
			if !tc.same && g == baseN {
				t.Errorf("expected a change, got the same bytes:\n%s", g)
			}
		})
	}
}

// gateAgain gates the go w.Cleanup(ctx) statement of src under constName,
// building the candidate by hand at the statement's offsets.
func gateAgain(src, constName string) ([]byte, error) {
	off := strings.Index(src, "go w.Cleanup(ctx)")
	if off < 0 {
		return nil, errors.New("no go w.Cleanup(ctx) statement in text")
	}
	c := scan.Candidate{
		Kind:       "job",
		File:       "cmd/worker/main.go",
		HandlerOff: off,
		HandlerEnd: off + len("go w.Cleanup(ctx)"),
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil, err
	}
	a := &adopter{src: []byte(src), f: f, fset: fset, pkg: Pkg{}, flags: "flags"}
	edits, err := a.gateJob(c, constName)
	if err != nil {
		return nil, err
	}
	return ApplyEdits([]byte(src), edits)
}
