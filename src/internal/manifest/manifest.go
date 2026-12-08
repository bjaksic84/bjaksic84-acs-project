// Package manifest reads and writes the flags.json manifest (spec 5.2) at the
// root of a Go module.
package manifest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// Flag is one entry of the manifest's flags object.
type Flag struct {
	FlagType     string `json:"flagType"`
	DefaultValue bool   `json:"defaultValue"`
	Description  string `json:"description"`
}

// Manifest is the flags.json document (spec 5.2). Flags is keyed by flag key.
type Manifest struct {
	Schema string `json:"$schema,omitempty"`
	Flags  map[string]Flag
}

// Path returns the manifest's path in the module at dir.
func Path(dir string) string {
	return filepath.Join(dir, "flags.json")
}

// Load reads and parses the manifest at dir. A missing file is not an error:
// it is an empty manifest, which is what a fresh module has before init.
func Load(dir string) (*Manifest, error) {
	data, err := os.ReadFile(Path(dir))
	if err != nil {
		if os.IsNotExist(err) {
			return &Manifest{}, nil
		}
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}
	if m.Flags == nil {
		m.Flags = map[string]Flag{}
	}
	return &m, nil
}

// Keys returns the manifest's flag keys in byte order (spec 8).
func (m *Manifest) Keys() []string {
	keys := make([]string, 0, len(m.Flags))
	for k := range m.Flags {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Write writes the manifest with two-space indentation, keys sorted and a
// final newline (spec 5.2).
func (m *Manifest) Write(dir string) error {
	type flagEntry struct {
		FlagType     string `json:"flagType"`
		DefaultValue bool   `json:"defaultValue"`
		Description  string `json:"description"`
	}
	doc := struct {
		Schema string               `json:"$schema,omitempty"`
		Flags  map[string]flagEntry `json:"flags"`
	}{Schema: m.Schema}
	doc.Flags = map[string]flagEntry{}
	for _, k := range m.Keys() {
		f := m.Flags[k]
		doc.Flags[k] = flagEntry{FlagType: f.FlagType, DefaultValue: f.DefaultValue, Description: f.Description}
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return fmt.Errorf("encode manifest: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(Path(dir), data, 0o644); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}
	return nil
}
