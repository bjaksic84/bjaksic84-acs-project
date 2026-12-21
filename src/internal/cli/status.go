package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/config"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gen"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/manifest"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// statusFlags registers status's flags (spec 6.8).
func statusFlags(fs *flag.FlagSet) {
	registerDir(fs)
	fs.Bool("json", false, "print the status as JSON")
	fs.Bool("check", false, "exit 1 when the manifest and the code have drifted")
}

// statusUse is one place the code checks a flag (spec 6.8): file and line
// only, no func.
type statusUse struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

// statusFlag is one manifest flag in the status report (spec 6.8). Default
// is the manifest's defaultValue as raw JSON, because a flag in flags.json
// may be of any type (spec 5.2).
type statusFlag struct {
	Key         string          `json:"key"`
	Default     json.RawMessage `json:"default"`
	Description string          `json:"description"`
	Env         string          `json:"env"`
	Uses        []statusUse     `json:"uses"`
	// Flagd is the flag's defaultVariant in the flagd file: set only when
	// that file exists, "missing" when the flag is not in it (spec 6.8).
	Flagd string `json:"flagd,omitempty"`
}

// statusDoc is the document printed by `flagwire status --json` (spec 6.8).
// Every list is [] when empty, never null.
type statusDoc struct {
	Schema     string       `json:"schema"`
	Flags      []statusFlag `json:"flags"`
	Unused     []string     `json:"unused"`
	Undeclared []string     `json:"undeclared"`
}

// runStatus compares the module's flags.json with the flags its code checks
// (spec 6.8). It takes a fresh scan, as apply and adopt do. With --check it
// prints the same output and then exits 1 when the manifest and the code
// have drifted.
func runStatus(fs *flag.FlagSet, args []string) int {
	dir := fs.Lookup("dir").Value.String()
	jsonOut := fs.Lookup("json").Value.String() == "true"
	check := fs.Lookup("check").Value.String() == "true"

	_, doc, err := freshScan(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	m, err := manifest.Load(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	cfg, err := config.Load(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	if cfg.EnvPrefix == "" {
		cfg.EnvPrefix = "FLAG_"
	}
	if cfg.FlagdFile == "" {
		cfg.FlagdFile = "flags.flagd.json"
	}

	flagdVariants, flagdFile, err := loadFlagdVariants(dir, cfg.FlagdFile)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}

	uses, codeKeys := statusUses(doc)

	sd := statusDoc{
		Schema:     "flagwire.status/v1",
		Flags:      make([]statusFlag, 0, len(m.Flags)),
		Unused:     []string{},
		Undeclared: []string{},
	}
	for _, key := range m.Keys() {
		var entry struct {
			DefaultValue json.RawMessage `json:"defaultValue"`
		}
		if err := json.Unmarshal(m.Flags[key], &entry); err != nil {
			return failf(ExitFail, "decode flag %q: %v", key, err)
		}
		u := uses[key]
		if u == nil {
			u = []statusUse{}
		}
		sf := statusFlag{
			Key:         key,
			Default:     entry.DefaultValue,
			Description: m.Description(key),
			Env:         gen.EnvName(key, cfg.EnvPrefix),
			Uses:        u,
		}
		if flagdFile {
			if v, ok := flagdVariants[key]; ok {
				sf.Flagd = v
			} else {
				sf.Flagd = "missing"
			}
		}
		sd.Flags = append(sd.Flags, sf)
		if len(u) == 0 {
			sd.Unused = append(sd.Unused, key)
		}
	}
	for key := range codeKeys {
		if _, ok := m.Flags[key]; !ok {
			sd.Undeclared = append(sd.Undeclared, key)
		}
	}
	sort.Strings(sd.Undeclared)

	if jsonOut {
		data, err := json.MarshalIndent(sd, "", "  ")
		if err != nil {
			return failf(ExitFail, "encode status: %v", err)
		}
		fmt.Printf("%s\n", data)
	} else {
		printStatus(sd)
	}
	if check && (len(sd.Unused) > 0 || len(sd.Undeclared) > 0) {
		return ExitFail
	}
	return ExitOK
}

// statusUses merges a scan doc's flag uses by key (spec 6.8), keeping only
// the flagwire and openfeature uses, each reduced to file and line and
// sorted by file, then line. The second value holds the keys the code checks
// through flagwire or openfeature, whatever the SDK of the rest.
func statusUses(doc *scan.ScanDoc) (map[string][]statusUse, map[string]bool) {
	uses := map[string][]statusUse{}
	keys := map[string]bool{}
	for _, f := range doc.Flags {
		if f.SDK != "flagwire" && f.SDK != "openfeature" {
			continue
		}
		keys[f.Key] = true
		for _, u := range f.Uses {
			uses[f.Key] = append(uses[f.Key], statusUse{File: u.File, Line: u.Line})
		}
	}
	for _, list := range uses {
		sort.Slice(list, func(i, j int) bool {
			if list[i].File != list[j].File {
				return list[i].File < list[j].File
			}
			return list[i].Line < list[j].Line
		})
	}
	return uses, keys
}

// printStatus renders the report without --json (spec 6.8): one line per
// manifest flag, then the unused and undeclared lines when those lists are
// not empty.
func printStatus(sd statusDoc) {
	for _, f := range sd.Flags {
		if f.Flagd != "" {
			fmt.Printf("%s  default %s  %d uses  flagd %s\n", f.Key, defaultText(f.Default), len(f.Uses), f.Flagd)
			continue
		}
		fmt.Printf("%s  default %s  %d uses\n", f.Key, defaultText(f.Default), len(f.Uses))
	}
	if len(sd.Unused) > 0 {
		fmt.Printf("unused: %s\n", strings.Join(sd.Unused, ", "))
	}
	if len(sd.Undeclared) > 0 {
		fmt.Printf("undeclared: %s\n", strings.Join(sd.Undeclared, ", "))
	}
}

// loadFlagdVariants reads the flagd file (spec 6.8) and returns each flag's
// defaultVariant as written, true when the file exists and an error of the
// form <path>: <parser message> when it is not valid JSON.
func loadFlagdVariants(dir, path string) (map[string]string, bool, error) {
	data, err := os.ReadFile(filepath.Join(dir, path))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("read %s: %w", path, err)
	}
	var doc struct {
		Flags map[string]struct {
			DefaultVariant string `json:"defaultVariant"`
		} `json:"flags"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, false, fmt.Errorf("%s: %w", path, err)
	}
	v := make(map[string]string, len(doc.Flags))
	for k, e := range doc.Flags {
		v[k] = e.DefaultVariant
	}
	return v, true, nil
}

// defaultText renders a defaultValue for the plain report (spec 6.8): on or
// off for a boolean, the value as one line of compact JSON for any other type.
func defaultText(raw json.RawMessage) string {
	var b bool
	if err := json.Unmarshal(raw, &b); err == nil {
		if b {
			return "on"
		}
		return "off"
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, raw); err != nil {
		return strings.TrimSpace(string(raw))
	}
	return buf.String()
}
