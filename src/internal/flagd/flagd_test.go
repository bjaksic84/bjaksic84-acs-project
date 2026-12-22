package flagd

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestSyncNew(t *testing.T) {
	manifest := map[string]json.RawMessage{
		"admin":           json.RawMessage(`{"flagType":"boolean","defaultValue":true}`),
		"banner-text":     json.RawMessage(`{"flagType":"string"}`),
		"recommendations": json.RawMessage(`{"flagType":"boolean","defaultValue":false}`),
	}
	want := `{
  "$schema": "https://flagd.dev/schema/v0/flags.json",
  "flags": {
    "admin": {
      "defaultVariant": "on",
      "state": "ENABLED",
      "variants": {
        "off": false,
        "on": true
      }
    },
    "recommendations": {
      "defaultVariant": "off",
      "state": "ENABLED",
      "variants": {
        "off": false,
        "on": true
      }
    }
  }
}
`
	got, lines, err := Sync(manifest, nil)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if string(got) != want {
		t.Errorf("Sync bytes:\n--- got\n%s--- want\n%s", got, want)
	}
	wantLines := []Line{
		{Kind: Added, Key: "admin", Variant: "on"},
		{Kind: Skipped, Key: "banner-text"},
		{Kind: Added, Key: "recommendations", Variant: "off"},
	}
	if !reflect.DeepEqual(lines, wantLines) {
		t.Errorf("Sync lines: got %+v, want %+v", lines, wantLines)
	}
}

func TestSyncKeepsAndRemoves(t *testing.T) {
	existing := []byte(`{
  "$schema": "https://flagd.dev/schema/v0/flags.json",
  "$evaluators": {"segment": ["a"]},
  "flags": {
    "admin": {"defaultVariant": "off", "state": "ENABLED", "variants": {"off": false, "on": true}},
    "old-flag": {"defaultVariant": "on", "state": "ENABLED", "variants": {"off": false, "on": true}}
  }
}
`)
	manifest := map[string]json.RawMessage{
		"admin":   json.RawMessage(`{"flagType":"boolean","defaultValue":true}`),
		"catalog": json.RawMessage(`{"flagType":"boolean","defaultValue":true}`),
	}
	got, lines, err := Sync(manifest, existing)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	wantLines := []Line{
		{Kind: Kept, Key: "admin", Variant: "off"},
		{Kind: Added, Key: "catalog", Variant: "on"},
		{Kind: Removed, Key: "old-flag"},
	}
	if !reflect.DeepEqual(lines, wantLines) {
		t.Errorf("Sync lines: got %+v, want %+v", lines, wantLines)
	}
	var doc struct {
		Flags map[string]json.RawMessage `json:"flags"`
	}
	if err := json.Unmarshal(got, &doc); err != nil {
		t.Fatalf("parse output: %v", err)
	}
	if _, ok := doc.Flags["admin"]; !ok {
		t.Error("admin missing from output")
	}
	if _, ok := doc.Flags["old-flag"]; ok {
		t.Error("old-flag not removed from output")
	}
	// $evaluators must survive the sync, as raw values.
	var top struct {
		Evaluators map[string]json.RawMessage `json:"$evaluators"`
	}
	if err := json.Unmarshal(got, &top); err != nil {
		t.Fatalf("parse output top: %v", err)
	}
	var seg []string
	if raw, ok := top.Evaluators["segment"]; !ok {
		t.Fatalf("$evaluators missing: got %+v", top.Evaluators)
	} else if err := json.Unmarshal(raw, &seg); err != nil || len(seg) != 1 || seg[0] != "a" {
		t.Errorf("$evaluators segment: got %s", raw)
	}
}

func TestToggle(t *testing.T) {
	file := []byte(`{
  "$schema": "https://flagd.dev/schema/v0/flags.json",
  "flags": {
    "admin": {"defaultVariant": "on", "state": "ENABLED", "variants": {"off": false, "on": true}}
  }
}
`)
	got, err := Toggle(file, "admin", "off")
	if err != nil {
		t.Fatalf("Toggle: %v", err)
	}
	var doc struct {
		Flags map[string]json.RawMessage `json:"flags"`
	}
	if err := json.Unmarshal(got, &doc); err != nil {
		t.Fatalf("parse output: %v", err)
	}
	var entry struct {
		DefaultVariant string          `json:"defaultVariant"`
		State          string          `json:"state"`
		Variants       map[string]bool `json:"variants"`
	}
	if err := json.Unmarshal(doc.Flags["admin"], &entry); err != nil {
		t.Fatalf("parse entry: %v", err)
	}
	if entry.DefaultVariant != "off" || entry.State != "ENABLED" || len(entry.Variants) != 2 {
		t.Errorf("entry: %+v", entry)
	}

	if _, err := Toggle(file, "missing", "on"); err != ErrFlagNotFound {
		t.Errorf("Toggle unknown key: got %v, want ErrFlagNotFound", err)
	}
}

// TestSyncNull and TestToggleNull cover files that are not flagd files: the
// top level, the flags value or a flag's entry is not a JSON object, null
// included. Both must fail with ErrBadFile before any change (spec 7.7).
func TestSyncNull(t *testing.T) {
	manifest := map[string]json.RawMessage{
		"admin": json.RawMessage(`{"flagType":"boolean","defaultValue":true}`),
	}
	bad := []struct {
		name string
		doc  string
	}{
		{"top level null", `null`},
		{"flags null", `{"flags": null}`},
		{"flag entry null", `{"flags": {"admin": null}}`},
	}
	for _, tc := range bad {
		_, _, err := Sync(manifest, []byte(tc.doc))
		if err == nil {
			t.Errorf("%s: Sync succeeded, want ErrBadFile", tc.name)
		} else if !errors.Is(err, ErrBadFile) {
			t.Errorf("%s: Sync: got %v, want ErrBadFile", tc.name, err)
		}
	}
}

func TestToggleNull(t *testing.T) {
	bad := []struct {
		name string
		doc  string
	}{
		{"top level null", `null`},
		{"flags null", `{"flags": null}`},
		{"flag entry null", `{"flags": {"admin": null}}`},
	}
	for _, tc := range bad {
		_, err := Toggle([]byte(tc.doc), "admin", "on")
		if !errors.Is(err, ErrBadFile) {
			t.Errorf("%s: Toggle: got %v, want ErrBadFile", tc.name, err)
		}
	}
}

// TestSyncKeepsTargeting covers HTML escaping in the encoders: targeting and
// $evaluators with <, > or & must survive a sync verbatim, unescaped
// (spec 7.7).
func TestSyncKeepsTargeting(t *testing.T) {
	existing := []byte(`{
  "$schema": "https://flagd.dev/schema/v0/flags.json",
  "$evaluators": {
    "small": ["a < b", "x & y", "z > w"]
  },
  "flags": {
    "admin": {
      "defaultVariant": "off",
      "state": "ENABLED",
      "variants": {"off": false, "on": true},
      "targeting": {
        "segment": {"user": "<50 & >5"}
      }
    }
  }
}
`)
	manifest := map[string]json.RawMessage{
		"admin": json.RawMessage(`{"flagType":"boolean","defaultValue":true}`),
	}
	got, lines, err := Sync(manifest, existing)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if lines[0].Kind != Kept {
		t.Fatalf("admin: got %+v, want kept", lines)
	}
	out := string(got)
	for _, want := range []string{`"a < b"`, `"x & y"`, `"z > w"`, `"<50 & >5"`} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing unescaped %s:\n%s", want, out)
		}
	}
	for _, esc := range []string{`\u003c`, `\u003e`, `\u0026`} {
		if strings.Contains(out, esc) {
			t.Errorf("output contains HTML escape %s:\n%s", esc, out)
		}
	}
}
