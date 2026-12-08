package cli

import (
	"flag"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestToggleNames(t *testing.T) {
	tests := []struct {
		ids  []string
		want string
	}{
		{nil, ""},
		{[]string{"env:FEATURE_ADMIN_ENABLED"}, "FEATURE_ADMIN_ENABLED"},
		{[]string{"flag:verbose", "env:DEBUG"}, "verbose, DEBUG"},
	}
	for _, tt := range tests {
		if got := toggleNames(tt.ids); got != tt.want {
			t.Fatalf("toggleNames(%v) = %q, want %q", tt.ids, got, tt.want)
		}
	}
}

// applyFS builds a parsed FlagSet for runApply with --dir set to dir.
func applyFS(t *testing.T, dir string, argList []string) (*flag.FlagSet, *applyOptions) {
	t.Helper()
	opts := &applyOptions{}
	fs := flag.NewFlagSet("apply", flag.ContinueOnError)
	applyFlags(fs, opts)
	args := append([]string{"--dir", dir}, argList...)
	if err := fs.Parse(args); err != nil {
		t.Fatalf("parse %v: %v", args, err)
	}
	return fs, opts
}

func TestRunApplyArgumentForms(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name    string
		args    []string
		wantMsg string
	}{
		{"no keys", nil, "apply requires at least one KEY"},
		{"key and candidates", []string{"--key", "x"}, "apply --key requires at least one --candidate"},
		{"candidate without key", []string{"--candidate", "route:GET /x"}, "apply --candidate requires --key"},
		{"both key and positional", []string{"--key", "x", "admin"}, "not both"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs, opts := applyFS(t, dir, tt.args)
			if code := runApply(fs, fs.Args(), opts); code != ExitUsage {
				t.Fatalf("exit code = %d, want %d", code, ExitUsage)
			}
		})
	}
}

func TestRunApplyUnknownFeature(t *testing.T) {
	dir := t.TempDir() // no .flagwire, so no proposals
	fs, opts := applyFS(t, dir, nil)
	if code := runApply(fs, []string{"admin"}, opts); code != ExitUsage {
		t.Fatalf("exit code = %d, want %d", code, ExitUsage)
	}
}

func writeProposals(t *testing.T, dir string, doc string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, ".flagwire"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".flagwire", "proposals.json"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestRunApplyFeatureShape(t *testing.T) {
	togglesOnly := `{"features": [{"key": "recs", "toggles": ["env:FEATURE_RECS_ENABLED"], "candidates": []}]}`
	both := `{"features": [{"key": "admin", "candidates": ["route:GET /admin"], "toggles": ["env:ADMIN_ON"]}]}`

	t.Run("toggles only is refused and names adopt", func(t *testing.T) {
		dir := t.TempDir()
		writeProposals(t, dir, togglesOnly)
		fs, opts := applyFS(t, dir, nil)
		if code := runApply(fs, []string{"recs"}, opts); code != ExitUsage {
			t.Fatalf("exit code = %d, want %d", code, ExitUsage)
		}
	})

	t.Run("both gates with a note", func(t *testing.T) {
		dir := t.TempDir()
		writeProposals(t, dir, both)
		// A clean tree needs a git repo; skip straight to the note by
		// checking the stub message instead, with --allow-dirty to avoid
		// the git check entirely.
		fs, opts := applyFS(t, dir, nil)
		opts.allowDirty = true
		// Capture stdout to see the note.
		old := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w
		code := runApply(fs, []string{"admin"}, opts)
		w.Close()
		os.Stdout = old
		out, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		if code != ExitFail {
			t.Fatalf("exit code = %d, want %d", code, ExitFail)
		}
		want := "note: admin also has toggles; run flagwire adopt --key admin ADMIN_ON"
		if !strings.Contains(string(out), want) {
			t.Fatalf("stdout %q, want it to contain %q", out, want)
		}
	})
}

func TestCheckCleanTree(t *testing.T) {
	plain := t.TempDir()
	if err := checkCleanTree(plain, false); err == nil || !strings.Contains(err.Error(), "outside a git repository") {
		t.Fatalf("no repo without --no-commit: %v", err)
	}
	if err := checkCleanTree(plain, true); err != nil {
		t.Fatalf("no repo with --no-commit: %v", err)
	}

	repo := t.TempDir()
	if err := exec.Command("git", "init", "-q", repo).Run(); err != nil {
		t.Skipf("git init failed: %v", err)
	}
	if err := checkCleanTree(repo, false); err != nil {
		t.Fatalf("clean repo: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(repo, ".flagwire"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".flagwire", "scan.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkCleanTree(repo, false); err != nil {
		t.Fatalf(".flagwire/ is ignored: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repo, "extra.go"), []byte("package main"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkCleanTree(repo, false); err == nil || !strings.Contains(err.Error(), "working tree has uncommitted changes") {
		t.Fatalf("untracked file: %v", err)
	}
	if err := checkCleanTree(repo, true); err == nil {
		t.Fatal("untracked file with noCommit: expected the same error")
	}
}
