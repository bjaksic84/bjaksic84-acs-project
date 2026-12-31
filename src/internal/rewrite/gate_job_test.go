package rewrite

import (
	"errors"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"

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
// leaves the bytes alone, also under another key's gate (spec 6.5,
// Idempotence); anything else re-gates.
func TestGateJobAgain(t *testing.T) {
	base := string(mustRead(t, filepath.Join(repoRoot, "tests", "golden",
		"worker-cleanup", "cmd", "worker", "main.go")))
	const (
		job  = "\t\tgo w.Cleanup(ctx)\n"
		cond = "if flags.Enabled(ctx, flags.Cleanup, true) {\n"
		stop = "\t\tstop()\n"
	)
	tests := []struct {
		name      string
		old, new  string // the golden's text, changed
		constName string
		same      bool
	}{
		{"same key", "", "", "Cleanup", true},
		{"other key", "", "", "Other", false},
		{"other key inside", job, "if flags.Enabled(ctx, flags.Other, true) {\n" + job + "}\n", "Cleanup", true},
		{"other key outside", cond + job + "\t}", "if flags.Enabled(ctx, flags.Other, true) {\n" + cond + job + "}\n}", "Other", true},
		{"other condition inside", job, "if ctx.Err() == nil {\n" + job + "}\n", "Cleanup", false},
		{"second statement", job, job + stop, "Cleanup", false},
		{"else", job, stop + "\t} else {\n" + job, "Cleanup", false},
		{"false", "flags.Cleanup, true)", "flags.Cleanup, false)", "Cleanup", false},
		{"other function", "flags.Enabled(", "flags.Other(", "Cleanup", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(base, tc.old) {
				t.Fatalf("the golden has no %q", tc.old)
			}
			src := strings.Replace(base, tc.old, tc.new, 1)
			got, err := gateAgain(src, tc.constName)
			if err != nil {
				t.Fatalf("gateAgain: %v", err)
			}
			if same := string(got) == src; same != tc.same {
				t.Errorf("same bytes: %v, want %v:\n%s", same, tc.same, got)
			}
		})
	}
	// A candidate where no go statement starts is an error, not a guess.
	_, err := GateFile([]byte(base), []Site{{C: scan.Candidate{Kind: "job"}, Key: "cleanup"}},
		"example.com/worker/internal/flags", Pkg{})
	if err == nil || !strings.Contains(err.Error(), "no go statement") {
		t.Errorf("a job at offset 0: %v", err)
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
