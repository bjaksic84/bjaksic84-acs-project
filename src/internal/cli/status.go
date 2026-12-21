package cli

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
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
		sd.Flags = append(sd.Flags, statusFlag{
			Key:         key,
			Default:     entry.DefaultValue,
			Description: m.Description(key),
			Env:         gen.EnvName(key, cfg.EnvPrefix),
			Uses:        u,
		})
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
		fmt.Printf("%s  default %s  %d uses\n", f.Key, defaultText(f.Default), len(f.Uses))
	}
	if len(sd.Unused) > 0 {
		fmt.Printf("unused: %s\n", strings.Join(sd.Unused, ", "))
	}
	if len(sd.Undeclared) > 0 {
		fmt.Printf("undeclared: %s\n", strings.Join(sd.Undeclared, ", "))
	}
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
