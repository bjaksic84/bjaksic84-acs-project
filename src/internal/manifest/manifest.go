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

// Flag is one entry of the manifest's flags object (spec 5.2).
type Flag struct {
	FlagType     string `json:"flagType"`
	DefaultValue bool   `json:"defaultValue"`
	Description  string `json:"description"`
}

// Manifest is the flags.json document (spec 5.2). Flags is keyed by flag key;
// each value is the flag entry's raw JSON, so Load and Write keep every flag
// they did not create, as is (spec 5.2).
type Manifest struct {
	Schema string
	Flags  map[string]json.RawMessage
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
			return &Manifest{Flags: map[string]json.RawMessage{}}, nil
		}
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	var doc struct {
		Schema string                     `json:"$schema"`
		Flags  map[string]json.RawMessage `json:"flags"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}
	flags := doc.Flags
	if flags == nil {
		flags = map[string]json.RawMessage{}
	}
	return &Manifest{Schema: doc.Schema, Flags: flags}, nil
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

// NewFlag encodes a flag entry as apply will write one (spec 5.2): fields in
// spec order, two-space indented to sit one level below the flags object of
// the document apply writes.
func NewFlag(flagType string, defaultValue bool, description string) (json.RawMessage, error) {
	f := Flag{FlagType: flagType, DefaultValue: defaultValue, Description: description}
	data, err := json.MarshalIndent(f, "    ", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode flag: %w", err)
	}
	return data, nil
}

// FlagOf decodes the flag entry at key; it is an error if the entry is not a
// JSON object with the spec 5.2 fields.
func (m *Manifest) FlagOf(key string) (Flag, error) {
	raw, ok := m.Flags[key]
	if !ok {
		return Flag{}, fmt.Errorf("manifest has no flag %q", key)
	}
	var f Flag
	if err := json.Unmarshal(raw, &f); err != nil {
		return Flag{}, fmt.Errorf("decode flag %q: %w", key, err)
	}
	return f, nil
}

// Description returns the description of the flag at key, whatever its
// flagType and other fields, which is all the generated package needs of
// it (spec 8.1): "" when the flag has none, or no string one. A flag apply
// didn't create may be of any type (spec 5.2), so FlagOf's boolean shape
// can't be asked of it.
func (m *Manifest) Description(key string) string {
	var f struct {
		Description string `json:"description"`
	}
	_ = json.Unmarshal(m.Flags[key], &f)
	return f.Description
}

// Write writes the manifest with two-space indentation, keys sorted and a
// final newline (spec 5.2). Every flag it did not create is kept as is.
func (m *Manifest) Write(dir string) error {
	flags := m.Flags
	if flags == nil {
		flags = map[string]json.RawMessage{}
	}
	doc := struct {
		Schema string                     `json:"$schema,omitempty"`
		Flags  map[string]json.RawMessage `json:"flags"`
	}{Schema: m.Schema, Flags: flags}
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
