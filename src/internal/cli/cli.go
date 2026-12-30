// Package cli implements flagwire's command dispatch, flags and exit codes.
package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Exit codes (spec section 4).
const (
	ExitOK       = 0 // success, including "nothing to do"
	ExitFail     = 1 // runtime failure
	ExitUsage    = 2 // usage error: unknown command or flag, wrong arguments
	ExitVerify   = 3 // verification failed; every change was rolled back
	ExitNoModule = 4 // not a Go module, or flagwire is not initialised there
)

// Version is printed by `flagwire version`. It defaults to "dev" and can be
// set at build time with -ldflags "-X .../internal/cli.Version=...".
var Version = "dev"

type command struct {
	name        string
	desc        string
	flags       func(fs *flag.FlagSet) // registers the command's flags; nil for none
	noArgs      bool                   // takes no positional arguments (exit 2 if any)
	needsModule bool                   // requires a go.mod in --dir (exit 4 if missing)
	needsInit   bool                   // additionally requires flagwire init there
	run         func(fs *flag.FlagSet, args []string) int
}

// Main dispatches os.Args[1:] and returns the process exit code.
func Main(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(os.Stdout, usageText())
		return ExitUsage
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(os.Stdout, usageText())
		return ExitOK
	}
	if strings.HasPrefix(args[0], "-") {
		return failf(ExitUsage, "unknown flag %q", args[0])
	}
	cmd, ok := lookup(args[0])
	if !ok {
		return failf(ExitUsage, "unknown command %q", args[0])
	}
	fs := flag.NewFlagSet(cmd.name, flag.ContinueOnError)
	fs.SetOutput(io.Discard) // errors are reported as `flagwire: <message>`
	if cmd.flags != nil {
		cmd.flags(fs)
	}
	pos, err := splitFlags(fs, args[1:])
	if err != nil {
		return failf(ExitUsage, "%v", err)
	}
	if cmd.noArgs && len(pos) > 0 {
		return failf(ExitUsage, "%s takes no arguments", cmd.name)
	}
	if cmd.needsModule {
		dir := fs.Lookup("dir").Value.String()
		if err := checkGoMod(dir); err != nil {
			return failf(ExitNoModule, "%v", err)
		}
		if cmd.needsInit {
			if err := checkInit(dir); err != nil {
				return failf(ExitNoModule, "%v", err)
			}
		}
	}
	return cmd.run(fs, pos)
}

// checkGoMod reports whether dir is the root of a Go module (spec section 4).
func checkGoMod(dir string) error {
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
		return fmt.Errorf("no go.mod in %s", dir)
	}
	return nil
}

// checkInit reports whether flagwire has been initialised in the module at dir.
func checkInit(dir string) error {
	if _, err := os.Stat(filepath.Join(dir, "flagwire.toml")); err != nil {
		return fmt.Errorf("flagwire is not initialised in %s; run flagwire init", dir)
	}
	return nil
}

// splitFlags parses flags from args in any position relative to the
// positional arguments (spec 4): parse, take the first argument, parse the
// rest again. It returns the positional arguments in order.
func splitFlags(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		rest := fs.Args()
		if len(rest) == 0 {
			break
		}
		pos = append(pos, rest[0])
		args = rest[1:]
	}
	return pos, nil
}

func lookup(name string) (command, bool) {
	for _, c := range commands() {
		if c.name == name {
			return c, true
		}
	}
	return command{}, false
}

// failf prints `flagwire: <message>` to stderr and returns the exit code.
func failf(code int, format string, args ...any) int {
	fmt.Fprintf(os.Stderr, "flagwire: "+format+"\n", args...)
	return code
}

// warnf prints `flagwire: warning: <message>` to stderr (spec 4).
func warnf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "flagwire: warning: "+format+"\n", args...)
}

func usageText() string {
	var b strings.Builder
	b.WriteString("flagwire adds OpenFeature feature flags to Go codebases.\n\n")
	b.WriteString("Usage: flagwire <command> [flags] [args]\n\nCommands:\n")
	for _, c := range commands() {
		fmt.Fprintf(&b, "  %s  %s\n", c.name, c.desc)
	}
	b.WriteString("\nFlags:\n  --dir DIR  select the Go module (default: current directory)\n")
	return b.String()
}
