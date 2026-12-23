// Package flagd builds and edits the flagd flag file (spec 7.7). The file is
// written like the manifest: two-space indentation, keys sorted, a final
// newline. Entries and top-level keys that flagwire did not create are kept
// as raw JSON, so toggles and any targeting survive a sync.
package flagd

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

// Schema is the $schema value every flagd file carries (spec 7.7).
const Schema = "https://flagd.dev/schema/v0/flags.json"

// Kind says what sync did to one flag (spec 7.7, 9.4).
type Kind int

// The kinds, in the order sync emits them for a key.
const (
	Added   Kind = iota // in the manifest, boolean, not in the file
	Kept                // in the manifest and in the file: entry kept as is
	Removed             // in the file, not in the manifest
	Skipped             // in the manifest, not a boolean flag
)

// Line is one flag of the sync report, in key order (spec 9.4).
type Line struct {
	Kind    Kind
	Key     string
	Variant string // the flag's defaultVariant: for Added and Kept
}

// ErrFlagNotFound is returned by Toggle for a key that is not in the file.
var ErrFlagNotFound = errors.New("flag not found")

// ErrBadFile is wrapped by every error for a file that is not a flagd file:
// the top level, the flags value or a flag's entry is not a JSON object,
// null included (spec 7.7).
var ErrBadFile = errors.New("not a flagd file")

// flagDef is what sync reads from a manifest flag entry (spec 5.2). The
// default value stays raw: only boolean flags' values are ever decoded.
type flagDef struct {
	FlagType     string          `json:"flagType"`
	DefaultValue json.RawMessage `json:"defaultValue"`
}

// Sync builds the flagd file's bytes from the manifest's flags and the
// existing file (empty or nil when the file is missing) (spec 7.7). Every
// flag already in the file and every top-level key besides flags is kept as
// raw JSON. The report has one line per flag, in key order over the union of
// the manifest's and the file's keys (spec 9.4).
func Sync(manifestFlags map[string]json.RawMessage, existing []byte) ([]byte, []Line, error) {
	top, fileFlags, err := parseExisting(existing)
	if err != nil {
		return nil, nil, err
	}
	top["$schema"] = json.RawMessage(`"` + Schema + `"`)

	lines := []Line{}
	for _, key := range sortedKeys(manifestFlags) {
		var def flagDef
		if err := json.Unmarshal(manifestFlags[key], &def); err != nil {
			return nil, nil, fmt.Errorf("parse manifest flag %q: %w", key, err)
		}
		if def.FlagType != "boolean" {
			lines = append(lines, Line{Kind: Skipped, Key: key})
			continue
		}
		if raw, ok := fileFlags[key]; ok {
			var kept struct {
				DefaultVariant string `json:"defaultVariant"`
			}
			if err := json.Unmarshal(raw, &kept); err != nil {
				return nil, nil, fmt.Errorf("%w: parse flagd entry %q: %v", ErrBadFile, key, err)
			}
			lines = append(lines, Line{Kind: Kept, Key: key, Variant: kept.DefaultVariant})
			continue
		}
		variant := "off"
		if def.DefaultValue != nil {
			var dv bool
			if err := json.Unmarshal(def.DefaultValue, &dv); err != nil {
				return nil, nil, fmt.Errorf("parse manifest flag %q: %w", key, err)
			}
			if dv {
				variant = "on"
			}
		}
		fileFlags[key] = json.RawMessage(fmt.Sprintf(`{"defaultVariant":%q,"state":"ENABLED","variants":{"off":false,"on":true}}`, variant))
		lines = append(lines, Line{Kind: Added, Key: key, Variant: variant})
	}
	for _, key := range sortedKeys(fileFlags) {
		if _, ok := manifestFlags[key]; ok {
			continue
		}
		delete(fileFlags, key)
		lines = append(lines, Line{Kind: Removed, Key: key})
	}

	flagsData, err := encode(fileFlags)
	if err != nil {
		return nil, nil, fmt.Errorf("encode flags: %w", err)
	}
	top["flags"] = flagsData
	data, err := encode(top)
	if err != nil {
		return nil, nil, fmt.Errorf("encode flagd file: %w", err)
	}
	return data, lines, nil
}

// Toggle sets the flag's defaultVariant to on or off and returns the file's
// new bytes (spec 7.7). Only the flag's defaultVariant changes: the entry is
// decoded as raw fields, so everything else in it survives.
func Toggle(data []byte, key, variant string) ([]byte, error) {
	top, flags, err := parseExisting(data)
	if err != nil {
		return nil, err
	}
	raw, ok := flags[key]
	if !ok {
		return nil, ErrFlagNotFound
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, fmt.Errorf("parse flagd entry %q: %w", key, err)
	}
	fields["defaultVariant"] = json.RawMessage(`"` + variant + `"`)
	entry, err := encode(fields)
	if err != nil {
		return nil, fmt.Errorf("encode flag %q: %w", key, err)
	}
	flags[key] = entry
	flagsData, err := encode(flags)
	if err != nil {
		return nil, fmt.Errorf("encode flags: %w", err)
	}
	top["flags"] = flagsData
	out, err := encode(top)
	if err != nil {
		return nil, fmt.Errorf("encode flagd file: %w", err)
	}
	return out, nil
}

// parseExisting reads the flagd file's top-level keys as raw values. A
// missing or empty file is an empty document, which is what a fresh module
// has before the first sync. A file that is not a flagd file fails with an
// error wrapping ErrBadFile before anything is built on it (spec 7.7).
func parseExisting(data []byte) (map[string]json.RawMessage, map[string]json.RawMessage, error) {
	top := map[string]json.RawMessage{}
	flags := map[string]json.RawMessage{}
	if len(data) == 0 {
		return top, flags, nil
	}
	if !isObject(data) {
		return nil, nil, fmt.Errorf("not a JSON object: %w", ErrBadFile)
	}
	if err := json.Unmarshal(data, &top); err != nil {
		return nil, nil, fmt.Errorf("%w: parse flagd file: %v", ErrBadFile, err)
	}
	raw, ok := top["flags"]
	if !ok {
		return top, flags, nil
	}
	if !isObject(raw) {
		return nil, nil, fmt.Errorf("flags is not a JSON object: %w", ErrBadFile)
	}
	if err := json.Unmarshal(raw, &flags); err != nil {
		return nil, nil, fmt.Errorf("%w: parse flagd file: %v", ErrBadFile, err)
	}
	for _, key := range sortedKeys(flags) {
		if !isObject(flags[key]) {
			return nil, nil, fmt.Errorf("flag %q is not a JSON object: %w", key, ErrBadFile)
		}
	}
	return top, flags, nil
}

// isObject reports whether raw is a JSON object: the first non-whitespace
// byte is {. JSON null, arrays, strings and numbers are not, and null is
// the one that json.Unmarshal would silently accept into a map.
func isObject(raw []byte) bool {
	for _, b := range raw {
		switch b {
		case ' ', '\t', '\n', '\r':
			continue
		default:
			return b == '{'
		}
	}
	return false
}

func sortedKeys(m map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// encode writes one value as a flagd document: two-space indentation, sorted
// keys, no HTML escaping, and the final newline Encode adds (spec 7.7).
// RawMessage values keep their bytes verbatim and get re-indented, so
// targeting and $evaluators survive unescaped.
func encode(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
