package cli

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

func TestAdoptSubject(t *testing.T) {
	cases := []struct {
		names []string
		want  string
	}{
		{[]string{"FEATURE_X"}, "feat(flags): adopt FEATURE_X as a feature flag"},
		{[]string{"A", "B"}, "feat(flags): adopt A, B as feature flags"},
		{[]string{"A", "B", "C"}, "feat(flags): adopt A, B, C as feature flags"},
	}
	for _, c := range cases {
		if got := adoptSubject(c.names); got != c.want {
			t.Errorf("adoptSubject(%v) = %q, want %q", c.names, got, c.want)
		}
	}
}

func TestAdoptFlags(t *testing.T) {
	opts := &adoptOptions{}
	fs := flag.NewFlagSet("adopt", flag.ContinueOnError)
	adoptFlags(fs, opts)
	for _, name := range []string{"dir", "key", "all", "no-verify", "no-commit", "allow-dirty"} {
		if fs.Lookup(name) == nil {
			t.Errorf("flag -%s not registered", name)
		}
	}
	if err := fs.Parse([]string{"--key", "x", "--all"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !opts.all || opts.key.value != "x" || opts.noVerify || opts.noCommit || opts.allowDirty {
		t.Errorf("options after parse: %+v", opts)
	}
}

// TestAdoptScan: adopt scans afresh (spec 6.7, D-062). A .flagwire/scan.json
// left by an earlier run, with lines from before an edit, is neither read
// nor rewritten, and adopt writes none when there is none.
func TestAdoptScan(t *testing.T) {
	src := "package main\n\nimport \"os\"\n\nfunc main() {\n\t_ = os.Getenv(\"FEATURE_X\") == \"true\"\n}\n"
	stale := `{"schema":"flagwire.scan/v1","module":"example.com/m","toggles":[{"id":"env:FEATURE_X","kind":"env","name":"FEATURE_X","boolean":true,"via":["os.Getenv"],"reads":[{"file":"main.go","line":3,"fn":"main.main","via":"os.Getenv"}]}],"candidates":[],"flags":[]}`
	for _, saved := range []bool{true, false} {
		dir := writeModule(t, map[string]string{"main.go": src})
		p := filepath.Join(dir, ".flagwire", "scan.json")
		if saved {
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(stale), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		_, doc, err := adoptScan(dir)
		if err != nil {
			t.Fatalf("adoptScan: %v", err)
		}
		var lines []int
		for _, tg := range doc.Toggles {
			if tg.Name == "FEATURE_X" {
				for _, r := range tg.Reads {
					lines = append(lines, r.Line)
				}
			}
		}
		if len(lines) != 1 || lines[0] != 6 {
			t.Errorf("saved scan.json %v: FEATURE_X read on lines %v, want [6] from a fresh scan", saved, lines)
		}
		data, err := os.ReadFile(p)
		switch {
		case saved && string(data) != stale:
			t.Errorf("the saved scan.json changed: %s", data)
		case !saved && err == nil:
			t.Error("adopt wrote .flagwire/scan.json; only scan writes it (5.3)")
		}
	}
}

// TestAdoptScanBadConfig: a bad flagwire.toml is the error as is (spec 5.1),
// without a scan-module wrapper (D-068).
func TestAdoptScanBadConfig(t *testing.T) {
	dir := writeModule(t, map[string]string{
		"flagwire.toml": "providers = \"env\"\n",
	})
	_, _, err := adoptScan(dir)
	if err == nil || !strings.HasPrefix(err.Error(), "flagwire.toml:") {
		t.Fatalf("adoptScan error = %v, want it to start with %q", err, "flagwire.toml:")
	}
	if strings.Contains(err.Error(), "scan module:") {
		t.Errorf("error wraps the config error: %q", err)
	}
}

// TestAdoptNames: --all takes every boolean env toggle in the scan's order
// and no names besides; names are kept once each, in argument order; a name
// that isn't a boolean env toggle is refused.
func TestAdoptNames(t *testing.T) {
	doc := scan.ScanDoc{Toggles: []scan.Toggle{
		{Kind: "env", Name: "B", Boolean: true},
		{Kind: "env", Name: "PORT"},
		{Kind: "env", Name: "A", Boolean: true},
	}}
	cases := []struct {
		args    []string
		all     bool
		want    []string
		wantErr string
	}{
		{all: true, want: []string{"B", "A"}},
		{args: []string{"A"}, all: true, wantErr: "either NAME arguments or --all"},
		{args: []string{"A", "B", "A"}, want: []string{"A", "B"}},
		{args: []string{"PORT"}, wantErr: `unknown toggle "PORT"`},
		{wantErr: "at least one NAME"},
	}
	for _, c := range cases {
		got, err := adoptNames(doc, c.args, c.all)
		if c.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), c.wantErr) {
				t.Errorf("adoptNames(%v, %v) error = %v, want %q", c.args, c.all, err, c.wantErr)
			}
			continue
		}
		if err != nil || strings.Join(got, " ") != strings.Join(c.want, " ") {
			t.Errorf("adoptNames(%v, %v) = %v, %v; want %v", c.args, c.all, got, err, c.want)
		}
	}
}
