package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

func TestStatusUses(t *testing.T) {
	doc := &scan.ScanDoc{
		Flags: []scan.FlagUse{
			{SDK: "openfeature", Key: "a", Uses: []scan.Use{{File: "x.go", Line: 5}, {File: "x.go", Line: 2}}},
			{SDK: "launchdarkly", Key: "b", Uses: []scan.Use{{File: "z.go", Line: 9}}},
			{SDK: "flagwire", Key: "a", Uses: []scan.Use{{File: "y.go", Line: 1}}},
			{SDK: "unleash", Key: "c", Uses: []scan.Use{{File: "w.go", Line: 3}}},
		},
	}
	uses, keys := statusUses(doc)

	// flagwire and openfeature uses are merged by key, sorted by file then line.
	wantA := []statusUse{{File: "x.go", Line: 2}, {File: "x.go", Line: 5}, {File: "y.go", Line: 1}}
	if !equalUses(uses["a"], wantA) {
		t.Fatalf("uses[a] = %+v, want %+v", uses["a"], wantA)
	}
	// launchdarkly and unleash are not counted as uses.
	if len(uses["b"]) != 0 || len(uses["c"]) != 0 {
		t.Fatalf("non-flagwire/openfeature keys have uses: b=%+v c=%+v", uses["b"], uses["c"])
	}
	// only flagwire and openfeature keys are tracked.
	if !keys["a"] {
		t.Fatalf("key %q not tracked", "a")
	}
	for _, k := range []string{"b", "c"} {
		if keys[k] {
			t.Fatalf("key %q tracked, want not tracked", k)
		}
	}
}

func TestDefaultText(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{`true`, "on"},
		{`false`, "off"},
		{`"blue"`, `"blue"`},
		{`3`, "3"},
		{`1.5`, "1.5"},
		{`"off"`, `"off"`},
		{`{"a": 1,
  "b": true}`, `{"a":1,"b":true}`},
	}
	for _, tt := range tests {
		if got := defaultText(json.RawMessage(tt.raw)); got != tt.want {
			t.Fatalf("defaultText(%s) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}

func TestPrintStatus(t *testing.T) {
	sd := statusDoc{
		Flags: []statusFlag{
			{Key: "a", Default: json.RawMessage("true"), Uses: []statusUse{{File: "x.go", Line: 1}}},
			{Key: "b", Default: json.RawMessage(`"blue"`), Uses: []statusUse{}},
		},
		Unused:     []string{"b"},
		Undeclared: []string{"c"},
	}
	got := captureStdout(t, func() { printStatus(sd) })
	want := "a  default on  1 uses\n" +
		"b  default \"blue\"  0 uses\n" +
		"unused: b\n" +
		"undeclared: c\n"
	if got != want {
		t.Fatalf("printStatus = %q, want %q", got, want)
	}
}

func TestPrintStatusOmitsEmptyLists(t *testing.T) {
	sd := statusDoc{
		Flags:      []statusFlag{{Key: "a", Default: json.RawMessage("false"), Uses: []statusUse{}}},
		Unused:     []string{},
		Undeclared: []string{},
	}
	got := captureStdout(t, func() { printStatus(sd) })
	want := "a  default off  0 uses\n"
	if got != want {
		t.Fatalf("printStatus = %q, want %q", got, want)
	}
}

func TestPrintStatusFlagd(t *testing.T) {
	sd := statusDoc{
		Flags: []statusFlag{
			{Key: "admin", Default: json.RawMessage("true"), Uses: []statusUse{}, Flagd: "on"},
			{Key: "catalog", Default: json.RawMessage("true"), Uses: []statusUse{}, Flagd: "missing"},
			{Key: "plain", Default: json.RawMessage("false"), Uses: []statusUse{}},
		},
		Unused:     []string{},
		Undeclared: []string{},
	}
	got := captureStdout(t, func() { printStatus(sd) })
	want := "admin  default on  0 uses  flagd on\n" +
		"catalog  default on  0 uses  flagd missing\n" +
		"plain  default off  0 uses\n"
	if got != want {
		t.Fatalf("printStatus = %q, want %q", got, want)
	}
}

func TestLoadFlagdVariants(t *testing.T) {
	dir := t.TempDir()
	if _, exists, err := loadFlagdVariants(dir, "flags.flagd.json"); err != nil || exists {
		t.Fatalf("missing file: err=%v exists=%v", err, exists)
	}
	valid := `{"flags":{"admin":{"defaultVariant":"off"}}}`
	if err := os.WriteFile(filepath.Join(dir, "flags.flagd.json"), []byte(valid), 0o644); err != nil {
		t.Fatal(err)
	}
	v, exists, err := loadFlagdVariants(dir, "flags.flagd.json")
	if err != nil || !exists || v["admin"] != "off" {
		t.Fatalf("valid file: v=%v exists=%v err=%v", v, exists, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "flags.flagd.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, exists, err := loadFlagdVariants(dir, "flags.flagd.json"); err == nil || exists {
		t.Fatalf("invalid file: exists=%v err=%v", exists, err)
	} else if !strings.Contains(err.Error(), "flags.flagd.json:") {
		t.Fatalf("invalid file error = %q, want it to name the path", err)
	}
}

func equalUses(got, want []statusUse) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

// captureStdout runs fn with stdout redirected, returning what it wrote.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()

	fn()

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}
