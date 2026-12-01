package cli

import (
	"flag"
	"fmt"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// commands lists every command available in this build, in help order. It is
// a function (not a var) so the list can reference handlers that render it.
func commands() []command {
	return []command{
		{name: "init", desc: "initialise flagwire in a Go module", flags: initFlags, needsModule: true, run: runInit},
		{name: "scan", desc: "report toggles, route candidates and flags in use", flags: registerDir, needsModule: true, run: runScan},
		{
			name:        "propose",
			desc:        "group findings into proposed features",
			flags:       proposeFlags,
			needsModule: true,
			needsInit:   true,
			run:         notImplemented("propose"),
		},
		{name: "apply", desc: "apply a proposed feature to the code", flags: registerDir, needsModule: true, needsInit: true, run: notImplemented("apply")},
		{name: "adopt", desc: "adopt an existing toggle as a flag", flags: registerDir, needsModule: true, needsInit: true, run: notImplemented("adopt")},
		{name: "status", desc: "show the state of this module's flags", flags: registerDir, needsModule: true, needsInit: true, run: notImplemented("status")},
		{name: "version", desc: "print the version", run: runVersion},
		{name: "help", desc: "show this help text", run: runHelp},
	}
}

// registerDir adds --dir, accepted by every command that reads a module.
func registerDir(fs *flag.FlagSet) {
	fs.String("dir", ".", "select the Go module (default: current directory)")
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
}

// runScan prints the scan report for the module at --dir (spec 6.3). In S0
// only route candidates are detected; toggles and flags in use land later.
func runScan(fs *flag.FlagSet, args []string) int {
	dir := fs.Lookup("dir").Value.String()
	report, err := scan.Report(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	fmt.Print(report)
	return ExitOK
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
