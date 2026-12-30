package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/config"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// commands lists every command available in this build, in help order. It is
// a function (not a var) so the list can reference handlers that render it.
func commands() []command {
	return []command{
		{name: "init", desc: "initialise flagwire in a Go module", flags: initFlags, noArgs: true, needsModule: true, run: runInit},
		{name: "scan", desc: "report toggles, route candidates and flags in use", flags: scanFlags, noArgs: true, needsModule: true, run: runScan},
		{
			name:        "propose",
			desc:        "group findings into proposed features",
			flags:       proposeFlags,
			noArgs:      true,
			needsModule: true,
			needsInit:   true,
			run:         runPropose,
		},
		applyCommand(),
		adoptCommand(),
		{name: "status", desc: "show the state of this module's flags", flags: statusFlags, noArgs: true, needsModule: true, needsInit: true, run: runStatus},
		authCommand(),
		{name: "pr", desc: "open a pull request for this branch's flags", flags: prFlags, noArgs: true, needsModule: true, needsInit: true, run: runPR},
		providerCommand(),
		syncCommand(),
		toggleCommand(),
		deployCommand(),
		{name: "version", desc: "print the version", noArgs: true, run: runVersion},
		{name: "help", desc: "show this help text", run: runHelp},
	}
}

// registerDir adds --dir, accepted by every command that reads a module.
func registerDir(fs *flag.FlagSet) {
	fs.String("dir", ".", "select the Go module (default: current directory)")
}

// scanFlags registers scan's flags (spec 6.3).
func scanFlags(fs *flag.FlagSet) {
	registerDir(fs)
	fs.Bool("json", false, "print the report as JSON")
}

// initFlags registers init's flags (spec 6.2).
func initFlags(fs *flag.FlagSet) {
	registerDir(fs)
	fs.Bool("force", false, "rewrite flagwire.toml even if it already exists")
	fs.String("flags-package", "", "package path for the generated flags package (default: internal/flags or flags)")
}

// proposeFlags registers propose's flags. --no-llm is defined from S0 even
// though the heuristic it selects only exists once propose is implemented.
func proposeFlags(fs *flag.FlagSet) {
	registerDir(fs)
	fs.Bool("no-llm", false, "group findings with the built-in heuristics, without a model")
	fs.Bool("json", false, "print the proposals as JSON")
}

// runScan prints the scan report for the module at --dir (spec 6.3). It loads
// the module with type information, reports toggles and route candidates and
// writes .flagwire/scan.json when that directory exists.
func runScan(fs *flag.FlagSet, args []string) int {
	dir := fs.Lookup("dir").Value.String()
	jsonOut := fs.Lookup("json").Value.String() == "true"

	mod, err := load.Load(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	if mod.IllTyped > 0 {
		fmt.Fprintf(os.Stderr, "flagwire: warning: %d packages did not type-check; some findings may be missing\n", mod.IllTyped)
	}
	doc, err := scan.BuildDoc(dir, mod)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return failf(ExitFail, "encode report: %v", err)
	}
	data = append(data, '\n')

	if jsonOut {
		os.Stdout.Write(data)
	} else {
		printPlain(doc)
	}
	if err := writeScanJSON(dir, data); err != nil {
		return failf(ExitFail, "%v", err)
	}
	return ExitOK
}

// printPlain renders the report without --json (spec 6.3.4): three exact
// heading lines and one free-format row per item.
func printPlain(doc scan.ScanDoc) {
	fmt.Printf("Toggles (%d)\n", len(doc.Toggles))
	for _, t := range doc.Toggles {
		if len(t.Reads) == 0 {
			continue
		}
		r := t.Reads[0]
		kind := "env"
		if t.Kind == "cli-flag" {
			kind = "flag"
		}
		shape := "string"
		if t.Boolean {
			shape = "boolean"
		}
		fmt.Printf("  %s  %s  %s  %s:%d\n", kind, t.Name, shape, r.File, r.Line)
	}
	fmt.Printf("Candidates (%d)\n", len(doc.Candidates))
	for _, c := range doc.Candidates {
		fmt.Printf("  route  %s  %s:%d\n", c.Pattern, c.File, c.Line)
	}
	fmt.Printf("Flags in use (%d)\n", len(doc.Flags))
	for _, f := range doc.Flags {
		var parts []string
		for _, u := range f.Uses {
			parts = append(parts, u.File+":"+strconv.Itoa(u.Line))
		}
		fmt.Printf("  %s  %s  %s\n", f.ID, f.Type, strings.Join(parts, ", "))
	}
}

// writeScanJSON writes .flagwire/scan.json with the exact bytes printed as
// JSON, but only when the .flagwire directory exists (spec 6.3).
func writeScanJSON(dir string, data []byte) error {
	dirPath := filepath.Join(dir, ".flagwire")
	fi, err := os.Stat(dirPath)
	if err != nil || !fi.IsDir() {
		return nil
	}
	p := filepath.Join(dirPath, "scan.json")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", p, err)
	}
	return nil
}

// runPropose groups the module's findings into proposed features (spec 6.4).
// Without a model configured (spec 5.1), or with --no-llm, it uses the
// built-in heuristics; the model-backed path is not available in this build.
// The proposals are always written to .flagwire/proposals.json, creating the
// directory when it is missing.
func runPropose(fs *flag.FlagSet, args []string) int {
	dir := fs.Lookup("dir").Value.String()
	jsonOut := fs.Lookup("json").Value.String() == "true"
	noLLM := fs.Lookup("no-llm").Value.String() == "true"

	if !noLLM {
		configured, err := modelConfigured(dir)
		if err != nil {
			return failf(ExitFail, "%v", err)
		}
		if configured {
			return failf(ExitFail, "model-backed propose is not available in this build; use --no-llm")
		}
	}

	mod, err := load.Load(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	if mod.IllTyped > 0 {
		fmt.Fprintf(os.Stderr, "flagwire: warning: %d packages did not type-check; some findings may be missing\n", mod.IllTyped)
	}
	doc, err := scan.BuildDoc(dir, mod)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}

	feats := scan.ProposeHeuristic(doc)
	data, err := json.MarshalIndent(feats, "", "  ")
	if err != nil {
		return failf(ExitFail, "encode proposals: %v", err)
	}
	data = append(data, '\n')
	if err := writeProposalsJSON(dir, data); err != nil {
		return failf(ExitFail, "%v", err)
	}

	if jsonOut {
		os.Stdout.Write(data)
	} else {
		for _, f := range feats.Features {
			fmt.Printf("%s  %s\n", f.Key, f.Description)
		}
	}
	return ExitOK
}

// modelConfigured reports whether a model is configured (spec 5.1): an
// [llm] table in flagwire.toml, or the FLAGWIRE_LLM_BASE_URL environment
// variable, which overrides the file. It returns the Load error for a bad
// flagwire.toml (spec 5.1), which the caller prints as is.
func modelConfigured(dir string) (bool, error) {
	cfg, err := config.Load(dir)
	if err != nil {
		return false, err
	}
	return cfg.ModelConfigured(), nil
}

// writeProposalsJSON writes .flagwire/proposals.json with the exact bytes
// printed as JSON, creating the .flagwire directory when it is missing
// (spec 6.4).
func writeProposalsJSON(dir string, data []byte) error {
	dirPath := filepath.Join(dir, ".flagwire")
	if err := os.MkdirAll(dirPath, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", dirPath, err)
	}
	p := filepath.Join(dirPath, "proposals.json")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", p, err)
	}
	return nil
}

func runVersion(fs *flag.FlagSet, args []string) int {
	fmt.Printf("flagwire %s\n", Version)
	return ExitOK
}

func runHelp(fs *flag.FlagSet, args []string) int {
	fmt.Print(usageText())
	return ExitOK
}

// notImplemented returns a stub handler for commands whose behaviour is
// implemented in a later slice. It reports the gap as a runtime failure so a
// stub never pretends to have done its job.
func notImplemented(name string) func(fs *flag.FlagSet, args []string) int {
	return func(fs *flag.FlagSet, args []string) int {
		return failf(ExitFail, "%s is not implemented yet", name)
	}
}
