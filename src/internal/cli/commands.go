package cli

import (
	"flag"
	"fmt"
)

// commands lists every command available in this build, in help order. It is
// a function (not a var) so the list can reference handlers that render it.
func commands() []command {
	return []command{
		{name: "init", desc: "initialise flagwire in a Go module", run: notImplemented("init")},
		{name: "scan", desc: "report toggles, route candidates and flags in use", run: notImplemented("scan")},
		{name: "propose", desc: "group findings into proposed features", run: notImplemented("propose")},
		{name: "apply", desc: "apply a proposed feature to the code", run: notImplemented("apply")},
		{name: "adopt", desc: "adopt an existing toggle as a flag", run: notImplemented("adopt")},
		{name: "status", desc: "show the state of this module's flags", run: notImplemented("status")},
		{name: "version", desc: "print the version", run: runVersion},
		{name: "help", desc: "show this help text", run: runHelp},
	}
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
