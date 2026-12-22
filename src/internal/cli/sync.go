package cli

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/config"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/flagd"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/manifest"
)

// syncCommand assembles sync's command entry (spec 7.7). Its one subcommand
// is `flagd`.
func syncCommand() command {
	return command{
		name:        "sync",
		desc:        "sync generated files from the manifest (flagd)",
		flags:       syncFlags,
		needsModule: true,
		needsInit:   true,
		run:         runSync,
	}
}

// syncFlags registers sync's flags (spec 7.7).
func syncFlags(fs *flag.FlagSet) {
	registerDir(fs)
	fs.String("file", "", "the flagd file to write (default: flagd_file from flagwire.toml)")
	fs.Bool("dry-run", false, "report the changes without writing")
}

// runSync dispatches sync's subcommands (spec 7.7). Anything else is a usage
// error (spec 4).
func runSync(fs *flag.FlagSet, args []string) int {
	if len(args) != 1 || args[0] != "flagd" {
		return failf(ExitUsage, "sync takes only the \"flagd\" subcommand")
	}
	return runSyncFlagd(fs)
}

// runSyncFlagd writes the flagd file from the manifest (spec 7.7): one
// report line per flag in key order, with a stderr warning for every
// non-boolean manifest flag, then `wrote <path>` when not --dry-run.
func runSyncFlagd(fs *flag.FlagSet) int {
	dir := fs.Lookup("dir").Value.String()
	dryRun := fs.Lookup("dry-run").Value.String() == "true"

	m, err := manifest.Load(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	cfg, err := config.Load(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	if cfg.FlagdFile == "" {
		cfg.FlagdFile = "flags.flagd.json"
	}
	file := fs.Lookup("file").Value.String()
	if file == "" {
		file = cfg.FlagdFile
	}

	path := filepath.Join(dir, file)
	var existing []byte
	if data, err := os.ReadFile(path); err == nil {
		existing = data
	} else if !os.IsNotExist(err) {
		return failf(ExitFail, "read %s: %v", file, err)
	}

	data, lines, err := flagd.Sync(m.Flags, existing)
	if err != nil {
		if errors.Is(err, flagd.ErrBadFile) {
			return failf(ExitFail, "%s: %v", file, err)
		}
		return failf(ExitFail, "%v", err)
	}
	sort.SliceStable(lines, func(i, j int) bool { return lines[i].Key < lines[j].Key })

	for _, l := range lines {
		switch l.Kind {
		case flagd.Skipped:
			fmt.Fprintf(os.Stderr, "flagwire: warning: %s is not a boolean flag; skipped\n", l.Key)
		case flagd.Removed:
			if dryRun {
				fmt.Printf("would remove %s\n", l.Key)
			} else {
				fmt.Printf("removed %s\n", l.Key)
			}
		case flagd.Added:
			if dryRun {
				fmt.Printf("would add %s (%s)\n", l.Key, l.Variant)
			} else {
				fmt.Printf("added %s (%s)\n", l.Key, l.Variant)
			}
		case flagd.Kept:
			if dryRun {
				fmt.Printf("would keep %s (%s)\n", l.Key, l.Variant)
			} else {
				fmt.Printf("kept %s (%s)\n", l.Key, l.Variant)
			}
		}
	}
	if dryRun {
		return ExitOK
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return failf(ExitFail, "create %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return failf(ExitFail, "write %s: %v", file, err)
	}
	fmt.Printf("wrote %s\n", file)
	return ExitOK
}
