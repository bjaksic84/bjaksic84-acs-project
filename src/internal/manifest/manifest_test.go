package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

const schemaURL = "https://raw.githubusercontent.com/open-feature/cli/refs/heads/main/schema/v0/flag-manifest.json"

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
		wantKey int
	}{
		{"missing file", "", false, 0},
		{"empty flags", `{"flags": {}}`, false, 0},
		{"no flags field", `{}`, false, 0},
		{"one flag", `{"flags": {"admin": {"flagType": "boolean", "defaultValue": true}}}`, false, 1},
		{"flag with another type and extra fields",
			`{"flags": {"beta": {"flagType": "string", "defaultValue": "off", "extra": 7}}}`, false, 1},
		{"bad json", `{nope`, true, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.content != "" {
				if err := os.WriteFile(filepath.Join(dir, "flags.json"), []byte(tt.content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			m, err := Load(dir)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Load: expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if len(m.Flags) != tt.wantKey {
				t.Fatalf("len(m.Flags) = %d, want %d", len(m.Flags), tt.wantKey)
			}
		})
	}
}

func TestKeysSorted(t *testing.T) {
	m := &Manifest{Flags: map[string]json.RawMessage{
		"beta-2": json.RawMessage(`{"flagType": "boolean", "defaultValue": true}`),
		"admin":  json.RawMessage(`{"flagType": "boolean", "defaultValue": true}`),
		"beta2":  json.RawMessage(`{"flagType": "boolean", "defaultValue": true}`),
	}}
	got := m.Keys()
	want := []string{"admin", "beta-2", "beta2"}
	if len(got) != len(want) {
		t.Fatalf("Keys() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Keys() = %v, want %v", got, want)
		}
	}
}

func TestNewFlagAndFlagOf(t *testing.T) {
	raw, err := NewFlag("boolean", true, "A")
	if err != nil {
		t.Fatalf("NewFlag: %v", err)
	}
	want := "{\n      \"flagType\": \"boolean\",\n      \"defaultValue\": true,\n      \"description\": \"A\"\n    }"
	if string(raw) != want {
		t.Fatalf("NewFlag bytes:\n%s\nwant:\n%s", raw, want)
	}
	m := &Manifest{Flags: map[string]json.RawMessage{"admin": raw}}
	f, err := m.FlagOf("admin")
	if err != nil {
		t.Fatalf("FlagOf: %v", err)
	}
	if f.FlagType != "boolean" || !f.DefaultValue || f.Description != "A" {
		t.Fatalf("FlagOf = %+v", f)
	}
	if _, err := m.FlagOf("missing"); err == nil {
		t.Fatal("FlagOf(missing): expected error, got nil")
	}
}

func TestWriteRoundTrip(t *testing.T) {
	dir := t.TempDir()
	alpha, err := NewFlag("boolean", false, "A")
	if err != nil {
		t.Fatal(err)
	}
	zeta, err := NewFlag("boolean", true, "Z")
	if err != nil {
		t.Fatal(err)
	}
	m := &Manifest{
		Schema: schemaURL,
		Flags:  map[string]json.RawMessage{"zeta": zeta, "alpha": alpha},
	}
	if err := m.Write(dir); err != nil {
		t.Fatalf("Write: %v", err)
	}
	data, err := os.ReadFile(Path(dir))
	if err != nil {
		t.Fatal(err)
	}
	want := `{
  "$schema": "https://raw.githubusercontent.com/open-feature/cli/refs/heads/main/schema/v0/flag-manifest.json",
  "flags": {
    "alpha": {
      "flagType": "boolean",
      "defaultValue": false,
      "description": "A"
    },
    "zeta": {
      "flagType": "boolean",
      "defaultValue": true,
      "description": "Z"
    }
  }
}
`
	if string(data) != want {
		t.Fatalf("written bytes:\n%s\nwant:\n%s", data, want)
	}
	m2, err := Load(dir)
	if err != nil {
		t.Fatalf("Load after Write: %v", err)
	}
	f, err := m2.FlagOf("alpha")
	if err != nil || f.Description != "A" || f.DefaultValue {
		t.Fatalf("round trip changed the flags: %+v (%v)", f, err)
	}
}

func TestWriteKeepsUnknownFlagAsIs(t *testing.T) {
	dir := t.TempDir()
	content := `{
  "$schema": "` + schemaURL + `",
  "flags": {
    "beta": {
      "description": "B",
      "defaultValue": "off",
      "flagType": "string",
      "extra": 7
    }
  }
}
`
	if err := os.WriteFile(Path(dir), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	m, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	admin, err := NewFlag("boolean", true, "A")
	if err != nil {
		t.Fatal(err)
	}
	m.Flags["admin"] = admin
	if err := m.Write(dir); err != nil {
		t.Fatalf("Write: %v", err)
	}
	data, err := os.ReadFile(Path(dir))
	if err != nil {
		t.Fatal(err)
	}
	want := `{
  "$schema": "` + schemaURL + `",
  "flags": {
    "admin": {
      "flagType": "boolean",
      "defaultValue": true,
      "description": "A"
    },
    "beta": {
      "description": "B",
      "defaultValue": "off",
      "flagType": "string",
      "extra": 7
    }
  }
}
`
	if string(data) != want {
		t.Fatalf("written bytes:\n%s\nwant:\n%s", data, want)
	}
}

func TestWriteEmptyFlags(t *testing.T) {
	dir := t.TempDir()
	m := &Manifest{Schema: schemaURL}
	if err := m.Write(dir); err != nil {
		t.Fatalf("Write: %v", err)
	}
	data, err := os.ReadFile(Path(dir))
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"$schema\": \"" + schemaURL + "\",\n  \"flags\": {}\n}\n"
	if string(data) != want {
		t.Fatalf("written bytes:\n%s\nwant:\n%s", data, want)
	}
}

// TestDescriptionAnyFlagType: Description reads a flag of any type, which
// FlagOf can't (spec 5.2: flags apply didn't create stay as they are).
func TestDescriptionAnyFlagType(t *testing.T) {
	m := &Manifest{Flags: map[string]json.RawMessage{
		"theme":  json.RawMessage(`{"flagType": "string", "defaultValue": "blue", "description": "Theme", "variants": {"blue": "blue"}}`),
		"limit":  json.RawMessage(`{"flagType": "integer", "defaultValue": 5}`),
		"broken": json.RawMessage(`{"description": 7}`),
	}}
	for key, want := range map[string]string{"theme": "Theme", "limit": "", "broken": "", "missing": ""} {
		if got := m.Description(key); got != want {
			t.Errorf("Description(%q) = %q, want %q", key, got, want)
		}
	}
}
