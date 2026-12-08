package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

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
	m := &Manifest{Flags: map[string]Flag{
		"beta-2": {},
		"admin":  {},
		"beta2":  {},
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

func TestWriteRoundTrip(t *testing.T) {
	dir := t.TempDir()
	m := &Manifest{
		Schema: "https://raw.githubusercontent.com/open-feature/cli/refs/heads/main/schema/v0/flag-manifest.json",
		Flags: map[string]Flag{
			"zeta":  {FlagType: "boolean", DefaultValue: true, Description: "Z"},
			"alpha": {FlagType: "boolean", DefaultValue: false, Description: "A"},
		},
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
	if m2.Flags["zeta"].Description != "Z" || m2.Flags["alpha"].DefaultValue {
		t.Fatalf("round trip changed the flags: %+v", m2.Flags)
	}
}
