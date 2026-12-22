package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/config"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gen"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gitx"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/manifest"
)

// providerCommand assembles provider's command entry (spec 7.6). It has
// two subcommands: `add ofrep` and `list`.
func providerCommand() command {
	return command{
		name:        "provider",
		desc:        "manage the flag providers (add ofrep, list)",
		flags:       providerFlags,
		needsModule: true,
		needsInit:   true,
		run:         runProvider,
	}
}

// providerFlags registers provider's flags (spec 7.6).
func providerFlags(fs *flag.FlagSet) {
	registerDir(fs)
	fs.Bool("no-verify", false, "skip verification")
	fs.Bool("no-commit", false, "do not commit the changes")
	fs.Bool("allow-dirty", false, "apply even if the working tree has uncommitted changes")
}

// runProvider dispatches provider's subcommands (spec 7.6). Anything else
// is a usage error (spec 4).
func runProvider(fs *flag.FlagSet, args []string) int {
	if len(args) == 0 {
		return failf(ExitUsage, "provider needs a subcommand: add or list")
	}
	switch args[0] {
	case "add":
		if len(args) != 2 || args[1] != "ofrep" {
			return failf(ExitUsage, "provider add takes only \"ofrep\"")
		}
		return runProviderAdd(fs)
	case "list":
		if len(args) != 1 {
			return failf(ExitUsage, "provider list takes no arguments")
		}
		return runProviderList(fs)
	default:
		return failf(ExitUsage, "unknown provider subcommand %q", args[0])
	}
}

// runProviderList prints one line per provider (spec 7.6).
func runProviderList(fs *flag.FlagSet) int {
	dir := fs.Lookup("dir").Value.String()
	cfg, err := config.Load(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	// env is always a provider (spec 5.1): print it first, then every
	// other provider in file order, once each.
	printed := map[string]bool{"env": true}
	fmt.Println("env")
	for _, p := range cfg.Providers {
		if !printed[p] {
			printed[p] = true
			fmt.Println(p)
		}
	}
	return ExitOK
}

// runProviderAdd runs `provider add ofrep` (spec 7.6): it appends ofrep to
// the file's providers, regenerates the flags package (adding
// setup_ofrep.go), adds the dependency, verifies and commits as apply
// does, with subject `feat(flags): add the ofrep flag provider`.
func runProviderAdd(fs *flag.FlagSet) int {
	dir := fs.Lookup("dir").Value.String()
	noVerify := fs.Lookup("no-verify").Value.String() == "true"
	noCommit := fs.Lookup("no-commit").Value.String() == "true"
	allowDirty := fs.Lookup("allow-dirty").Value.String() == "true"

	// flagwire.toml (spec 5.1), read before any change: a bad file is a
	// runtime failure carrying Load's message.
	tomlPath := filepath.Join(dir, "flagwire.toml")
	data, err := os.ReadFile(tomlPath)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	cfg, err := config.Load(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}

	// Already enabled: exit 0, before any git check (spec 7.6).
	if cfg.OFREP() {
		fmt.Println("provider ofrep is already enabled")
		return ExitOK
	}

	// Every key of the manifest names a Go constant (spec 8).
	m, err := manifest.Load(dir)
	if err != nil {
		return failf(ExitFail, "flags.json is not a valid manifest: %s", err)
	}
	if err := gen.ValidateKeys(m.Keys()); err != nil {
		return failf(ExitUsage, "%v", err)
	}

	// The git preconditions (spec 6.5) and the verify.commands check
	// (spec 5.1), both shared with apply.
	if err := gitx.CheckApplyPreconditions(dir, allowDirty, noCommit); err != nil {
		return failf(ExitFail, "%v", err)
	}
	cfg, err = verifyPrecheck(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}

	// Back up flagwire.toml before editing it, so a rollback restores it
	// (spec 7.6, 6.6).
	b := newBackup()
	if err := b.record(tomlPath); err != nil {
		return failf(ExitFail, "%v", err)
	}

	// Append ofrep to the raw file, keeping its comments and key order
	// (spec 5.1).
	new, err := config.AddProvider(data, "ofrep")
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	if err := os.WriteFile(tomlPath, new, 0o644); err != nil {
		return failf(ExitFail, "%v", err)
	}

	// Regenerate the flags package from the manifest as it stands: now
	// that ofrep is a provider, setup_ofrep.go is added and the other
	// files are unchanged (spec 7.6).
	genLine, _, err := applyGen(dir, b, m)
	if err != nil {
		return rollback(dir, b, nil, ExitFail, err)
	}

	// Output (spec 7.6): the `added` line, then the generated line, as
	// apply prints it.
	fmt.Println("added provider ofrep")
	fmt.Println(genLine)

	// Record go.mod and go.sum before step 6 changes them: they are in
	// the changed list (the commit stages them) and in the rollback list.
	for _, name := range []string{"go.mod", "go.sum"} {
		if err := b.record(filepath.Join(dir, name)); err != nil {
			return failf(ExitFail, "%v", err)
		}
	}

	// Add the dependencies: the OpenFeature SDK and, now, the OFREP
	// provider (spec 6.5 step 6). A failure rolls back and exits 1.
	if err := applyStep6(dir, true); err != nil {
		return rollback(dir, b, nil, ExitFail, err)
	}

	// Verify unless --no-verify, or an explicit commands = [] (spec 5.1),
	// which warn instead. A failure rolls back and exits 3.
	verified := false
	commands := verifyCommandsOf(cfg)
	if noVerify || len(commands) == 0 {
		warnf("verification skipped")
	} else {
		line, err := applyStep7(dir, commands)
		if err != nil {
			return rollback(dir, b, nil, ExitVerify, err)
		}
		verified = true
		fmt.Println(line)
	}

	// Commit unless --no-commit (spec 7.6): apply's commit with the
	// provider's subject and no flags, so no Flags: line; the branch is
	// the current one when it starts with flagwire/, else
	// flagwire/provider-ofrep.
	if !noCommit {
		cs := &commitState{}
		line, _, _, err := commitStep(dir, b, "feat(flags): add the ofrep flag provider",
			nil, []string{"provider-ofrep"}, commands, verified, cs)
		if err != nil {
			return rollback(dir, b, cs, ExitFail, err)
		}
		fmt.Println(line)
	}
	return ExitOK
}
