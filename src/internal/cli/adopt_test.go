package cli

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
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

func TestLoadScanDoc(t *testing.T) {
	src := `package main

import "os"

func main() {
	_ = os.Getenv("FEATURE_X") == "true"
}
`
	files := map[string]string{"main.go": src}

	t.Run("fresh scan is saved when scan.json is missing", func(t *testing.T) {
		dir := writeModule(t, files)
		mod, doc, err := loadScanDoc(dir)
		if err != nil {
			t.Fatalf("loadScanDoc: %v", err)
		}
		if mod == nil {
			t.Fatal("mod is nil")
		}
		found := false
		for _, tg := range doc.Toggles {
			if tg.Name == "FEATURE_X" {
				found = true
			}
		}
		if !found {
			t.Fatalf("FEATURE_X not in toggles: %+v", doc.Toggles)
		}
		if _, err := os.Stat(filepath.Join(dir, ".flagwire", "scan.json")); err != nil {
			t.Fatalf("scan.json not written: %v", err)
		}
	})

	t.Run("saved scan.json is reused, not re-scanned", func(t *testing.T) {
		dir := writeModule(t, files)
		seed := `{"schema":"flagwire.scan/v1","module":"example.com/m","toggles":[{"id":"env:MARKER","kind":"env","name":"MARKER","boolean":true,"via":["os.Getenv"],"reads":[{"file":"main.go","line":9,"fn":"main.main","via":"os.Getenv"}]}],"candidates":[],"flags":[]}`
		if err := os.MkdirAll(filepath.Join(dir, ".flagwire"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, ".flagwire", "scan.json"), []byte(seed), 0o644); err != nil {
			t.Fatal(err)
		}
		_, doc, err := loadScanDoc(dir)
		if err != nil {
			t.Fatalf("loadScanDoc: %v", err)
		}
		found := false
		for _, tg := range doc.Toggles {
			if tg.Name == "MARKER" && len(tg.Reads) == 1 && tg.Reads[0].Line == 9 {
				found = true
			}
		}
		if !found {
			t.Fatalf("saved scan.json was not reused; got %+v", doc.Toggles)
		}
	})

	t.Run("invalid scan.json is an error", func(t *testing.T) {
		dir := writeModule(t, files)
		if err := os.MkdirAll(filepath.Join(dir, ".flagwire"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, ".flagwire", "scan.json"), []byte("{not json"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, _, err := loadScanDoc(dir); err == nil {
			t.Fatal("expected an error for an invalid scan.json")
		}
	})
}
