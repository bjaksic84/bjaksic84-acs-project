package cli

import (
	"flag"
	"io"
	"os"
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
		{[]string{"flag:verbose", "env:DEBUG"}, "verbose DEBUG"},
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
	bothMulti := `{"features": [{"key": "admin", "candidates": ["route:GET /admin"], "toggles": ["env:ADMIN_ON", "env:OTHER_ON"]}]}`
	togglesOnlyMulti := `{"features": [{"key": "recs", "toggles": ["env:FEATURE_A", "env:FEATURE_B"], "candidates": []}]}`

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

	t.Run("toggles only with several names the names alone", func(t *testing.T) {
		dir := t.TempDir()
		writeProposals(t, dir, togglesOnlyMulti)
		fs, opts := applyFS(t, dir, nil)
		// Capture stderr to see the adopt suggestion.
		old := os.Stderr
		r, w, _ := os.Pipe()
		os.Stderr = w
		code := runApply(fs, []string{"recs"}, opts)
		w.Close()
		os.Stderr = old
		out, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		if code != ExitUsage {
			t.Fatalf("exit code = %d, want %d", code, ExitUsage)
		}
		want := "feature \"recs\" has toggles but no candidates; run flagwire adopt FEATURE_A FEATURE_B"
		if !strings.Contains(string(out), want) {
			t.Fatalf("stderr %q, want it to contain %q", out, want)
		}
	})

	t.Run("both with several names the names alone", func(t *testing.T) {
		dir := t.TempDir()
		writeProposals(t, dir, bothMulti)
		fs, opts := applyFS(t, dir, nil)
		opts.allowDirty = true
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
		want := "note: admin also has toggles; run flagwire adopt ADMIN_ON OTHER_ON"
		if !strings.Contains(string(out), want) {
			t.Fatalf("stdout %q, want it to contain %q", out, want)
		}
	})
}

// TestRunApplyEmptyKey: `--key ""` is a key like any other (spec 6.5), so it
// takes the --key form (not the positional form) and is refused by the
// section 8 key check (spec 6.5, exit 2).
func TestRunApplyEmptyKey(t *testing.T) {
	dir := t.TempDir()
	writeRouteModule(t, dir)
	fs, opts := applyFS(t, dir, []string{"--key", "", "--candidate", "route:GET /x"})
	old := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w
	code := runApply(fs, fs.Args(), opts)
	w.Close()
	os.Stderr = old
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if code != ExitUsage {
		t.Fatalf("exit code = %d, want %d", code, ExitUsage)
	}
	want := "flag key \"\" can't name a Go constant"
	if !strings.Contains(string(out), want) {
		t.Fatalf("stderr %q, want it to contain %q", out, want)
	}
}

// writeRouteModule writes a minimal Go module in dir with one GET route, so
// a fresh scan reports the candidate "route:GET /x".
func writeRouteModule(t *testing.T, dir string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/t\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	main := "package main\n\nimport \"net/http\"\n\nfunc beta(w http.ResponseWriter, r *http.Request) {}\n\nfunc main() {\n\thttp.HandleFunc(\"GET /x\", beta)\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(main), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestRunApplyKeyForm: the --key form's key is looked up among the proposals
// (spec 6.5), so a toggles-only feature is refused with the adopt error even
// in this form, while a key that names no proposal is allowed through
// (spec 6.5: the --key form gates chosen candidates under one key).
func TestRunApplyKeyForm(t *testing.T) {
	togglesOnly := `{"features": [{"key": "recs", "toggles": ["env:FEATURE_RECS_ENABLED"], "candidates": []}]}`

	t.Run("toggles-only key is refused", func(t *testing.T) {
		dir := t.TempDir()
		writeRouteModule(t, dir)
		writeProposals(t, dir, togglesOnly)
		fs, opts := applyFS(t, dir, []string{"--key", "recs", "--candidate", "route:GET /x"})
		if code := runApply(fs, fs.Args(), opts); code != ExitUsage {
			t.Fatalf("exit code = %d, want %d", code, ExitUsage)
		}
	})

	t.Run("key naming no proposal passes the shape checks", func(t *testing.T) {
		dir := t.TempDir()
		writeRouteModule(t, dir)
		writeProposals(t, dir, togglesOnly)
		fs, opts := applyFS(t, dir, []string{"--key", "fresh", "--candidate", "route:GET /x"})
		opts.allowDirty = true
		// "fresh" is not a proposal key; it must not be refused as unknown,
		// and there is no feature to note. It reaches the not-implemented stop.
		if code := runApply(fs, fs.Args(), opts); code != ExitFail {
			t.Fatalf("exit code = %d, want %d", code, ExitFail)
		}
	})
}

// TestRunApplyCandidateNotInFreshScan: a positional key's proposed
// candidates must still be in a fresh scan (spec 6.5).
func TestRunApplyCandidateNotInFreshScan(t *testing.T) {
	dir := t.TempDir()
	writeRouteModule(t, dir) // the scan reports only "route:GET /x"
	writeProposals(t, dir, `{"features": [{"key": "admin", "candidates": ["route:GET /gone"]}]}`)
	fs, opts := applyFS(t, dir, nil)
	opts.allowDirty = true
	if code := runApply(fs, []string{"admin"}, opts); code != ExitFail {
		t.Fatalf("exit code = %d, want %d", code, ExitFail)
	}
}

// TestRunApplyEmptyVerifyEntry: an empty or blank verify.commands entry is
// refused before any change (spec 5.1), through runApply offline. The
// refusal is before step 1, so the test needs no git repo (noCommit) and
// no network.
func TestRunApplyEmptyVerifyEntry(t *testing.T) {
	tomls := []string{
		"[verify]\ncommands = [\"\"]\n",
		"[verify]\ncommands = [\"   \"]\n",
		"[verify]\ncommands = [\"go build ./...\", \"\"]\n",
	}
	for _, toml := range tomls {
		dir := t.TempDir()
		writeRouteModule(t, dir)
		writeProposals(t, dir, `{"features": [{"key": "admin", "candidates": ["route:GET /x"]}]}`)
		if err := os.WriteFile(filepath.Join(dir, "flagwire.toml"), []byte(toml), 0o644); err != nil {
			t.Fatal(err)
		}
		fs, opts := applyFS(t, dir, nil)
		opts.noCommit = true
		old := os.Stderr
		r, w, _ := os.Pipe()
		os.Stderr = w
		code := runApply(fs, []string{"admin"}, opts)
		w.Close()
		os.Stderr = old
		out, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		if code != ExitFail {
			t.Fatalf("exit code = %d, want %d (stderr %q)", code, ExitFail, out)
		}
		if want := "flagwire: verify.commands has an empty entry"; !strings.Contains(string(out), want) {
			t.Fatalf("stderr %q, want it to contain %q", out, want)
		}
	}
}

// TestRunApplyUnknownCandidateID: a --candidate id that is not in a fresh
// scan is refused (spec 6.5).
func TestRunApplyUnknownCandidateID(t *testing.T) {
	dir := t.TempDir()
	writeRouteModule(t, dir)
	writeProposals(t, dir, `{"features": []}`)
	fs, opts := applyFS(t, dir, []string{"--key", "fresh", "--candidate", "route:GET /gone"})
	if code := runApply(fs, fs.Args(), opts); code != ExitUsage {
		t.Fatalf("exit code = %d, want %d", code, ExitUsage)
	}
}

// TestFreshScanBadConfig: a bad flagwire.toml is the error as is (spec 5.1),
// without a scan-module wrapper (D-068).
func TestFreshScanBadConfig(t *testing.T) {
	dir := writeModule(t, map[string]string{
		"flagwire.toml": "providers = \"env\"\n",
	})
	_, _, err := freshScan(dir)
	if err == nil || !strings.HasPrefix(err.Error(), "flagwire.toml:") {
		t.Fatalf("freshScan error = %v, want it to start with %q", err, "flagwire.toml:")
	}
	if strings.Contains(err.Error(), "scan module:") {
		t.Errorf("error wraps the config error: %q", err)
	}
}
