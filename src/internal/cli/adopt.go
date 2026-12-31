package cli

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gen"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gitx"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/manifest"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/rewrite"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// adoptCommand assembles adopt's command entry (spec 6.7). As with apply, a
// fresh options struct is bound to both the flag registration and the
// handler.
func adoptCommand() command {
	opts := &adoptOptions{}
	return command{
		name:        "adopt",
		desc:        "adopt an existing toggle as a flag",
		flags:       func(fs *flag.FlagSet) { adoptFlags(fs, opts) },
		needsModule: true,
		needsInit:   true,
		run: func(fs *flag.FlagSet, args []string) int {
			return runAdopt(fs, args, opts)
		},
	}
}

// adoptOptions holds adopt's flag values (spec 6.7).
type adoptOptions struct {
	key        keyFlag // --key: the flag key, valid for exactly one NAME
	all        bool
	noVerify   bool
	noCommit   bool
	allowDirty bool
}

// adoptFlags registers adopt's flags (spec 6.7).
func adoptFlags(fs *flag.FlagSet, opts *adoptOptions) {
	registerDir(fs)
	fs.Var(&opts.key, "key", "the flag key for the one NAME")
	fs.BoolVar(&opts.all, "all", false, "adopt every boolean env toggle")
	fs.BoolVar(&opts.noVerify, "no-verify", false, "skip verification")
	fs.BoolVar(&opts.noCommit, "no-commit", false, "do not commit the changes")
	fs.BoolVar(&opts.allowDirty, "allow-dirty", false, "adopt even if the working tree has uncommitted changes")
}

// adoptScan loads the module and scans it afresh, as apply does for its
// --candidate form (spec 6.5): the reads' lines are those of the code as it
// is now. .flagwire/scan.json is the last `scan` command's report (5.3);
// adopt neither reads nor writes it, since a report from before an edit, or
// before an earlier adopt, points at lines that have moved (D-062).
func adoptScan(dir string) (*load.Module, scan.ScanDoc, error) {
	mod, err := load.Load(dir)
	if err != nil {
		return nil, scan.ScanDoc{}, fmt.Errorf("load module: %w", err)
	}
	doc, err := scan.BuildDoc(dir, mod)
	if err != nil {
		return nil, scan.ScanDoc{}, err
	}
	return mod, doc, nil
}

// adoptNames returns the names adopt works on (spec 6.7): every boolean env
// toggle in the scan's order with --all, else the arguments in their order,
// each once. A name that isn't a boolean env toggle, no name at all, and
// names given with --all are usage errors.
func adoptNames(doc scan.ScanDoc, args []string, all bool) ([]string, error) {
	boolean := map[string]bool{}
	var every []string
	for _, t := range doc.Toggles {
		if t.Kind == "env" && t.Boolean && !boolean[t.Name] {
			boolean[t.Name] = true
			every = append(every, t.Name)
		}
	}
	if all {
		if len(args) > 0 {
			return nil, fmt.Errorf("adopt takes either NAME arguments or --all, not both")
		}
		if len(every) == 0 {
			return nil, fmt.Errorf("adopt --all found no boolean env toggle")
		}
		return every, nil
	}
	if len(args) == 0 {
		return nil, fmt.Errorf("adopt requires at least one NAME, or --all")
	}
	seen := map[string]bool{}
	var names []string
	for _, name := range args {
		if !boolean[name] {
			return nil, fmt.Errorf("unknown toggle %q; run flagwire scan", name)
		}
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	return names, nil
}

// runAdopt turns the given boolean env toggles into flags (spec 6.7): the
// original expression becomes the flag's fallback. Preconditions, backups,
// dependencies, verification and rollback work as in apply.
func runAdopt(fs *flag.FlagSet, args []string, opts *adoptOptions) int {
	dir := fs.Lookup("dir").Value.String()

	// A fresh scan: the reads' lines are those of the code as it is now.
	mod, doc, err := adoptScan(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}

	byName := map[string]scan.Toggle{}
	for _, t := range doc.Toggles {
		if t.Kind == "env" && t.Boolean {
			byName[t.Name] = t
		}
	}
	names, err := adoptNames(doc, args, opts.all)
	if err != nil {
		return failf(ExitUsage, "%v", err)
	}
	if opts.key.set && len(names) != 1 {
		return failf(ExitUsage, "adopt --key requires exactly one NAME")
	}

	// The key of each name: --key (one name only) or derived as in 6.4 rule 3.
	keys := make([]string, len(names))
	for i, name := range names {
		if opts.key.set {
			keys[i] = opts.key.value
		} else {
			keys[i] = scan.ToggleKey(name)
		}
	}

	// Every key of the manifest as adopt will leave it names a Go constant
	// (spec 6.7, section 8).
	m, err := manifest.Load(dir)
	if err != nil {
		return failf(ExitFail, "flags.json is not a valid manifest: %s", err)
	}
	seen := map[string]bool{}
	unique := make([]string, 0, len(keys)+len(m.Keys()))
	for _, k := range append(append([]string{}, m.Keys()...), keys...) {
		if !seen[k] {
			seen[k] = true
			unique = append(unique, k)
		}
	}
	if err := gen.ValidateKeys(unique); err != nil {
		return failf(ExitUsage, "%v", err)
	}

	// Git preconditions and flagwire.toml, as in apply (spec 6.7).
	if err := gitx.CheckApplyPreconditions(dir, opts.allowDirty, opts.noCommit); err != nil {
		return failf(ExitFail, "%v", err)
	}
	cfg, err := verifyPrecheck(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}

	flagsDir, err := flagsPackageDir(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	flagsPath := path.Join(mod.Path, filepath.ToSlash(flagsDir))
	imports := importNames(mod)

	// The reads of every name, per file: name argument order, then the scan's
	// file-then-line order within a name.
	perFile := map[string][]rewrite.AdoptRead{}
	for i, name := range names {
		for _, r := range byName[name].Reads {
			perFile[r.File] = append(perFile[r.File], rewrite.AdoptRead{Name: name, Key: keys[i], Read: r})
		}
	}
	files := make([]string, 0, len(perFile))
	for rel := range perFile {
		files = append(files, rel)
	}
	sort.Strings(files)

	// First pass: learn the skipped reads without changing anything (spec
	// 6.7: a name with any skipped read is not adopted at all).
	skippedBy := map[string][]rewrite.AdoptRead{}
	for _, rel := range files {
		lf, ok := moduleFile(mod, rel)
		if !ok {
			return failf(ExitFail, "toggle read in %s is not a module file", rel)
		}
		src, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil {
			return failf(ExitFail, "read %s: %v", rel, err)
		}
		_, skipped, err := rewrite.AdoptFile(src, perFile[rel], flagsPath, pkgOf(mod, lf.PkgPath, imports))
		if err != nil {
			return failf(ExitFail, "adopt %s: %v", rel, err)
		}
		for _, r := range skipped {
			skippedBy[r.Name] = append(skippedBy[r.Name], r)
		}
	}

	// Skipped reads print first: one line per read of a dropped name.
	for _, name := range names {
		for _, r := range skippedBy[name] {
			fmt.Printf("skipped %s at %s:%d: unsupported shape\n", name, r.Read.File, r.Read.Line)
		}
	}

	kept := []string{}
	keptKeys := []string{}
	for i, name := range names {
		if len(skippedBy[name]) == 0 {
			kept = append(kept, name)
			keptKeys = append(keptKeys, keys[i])
		}
	}
	if len(kept) == 0 {
		return failf(ExitFail, "nothing to adopt")
	}

	// Manifest and flags package, as in apply's steps 1-2 (spec 6.7): only the
	// kept names get entries.
	b := newBackup()
	descs := map[string]string{}
	for i, name := range kept {
		descs[keptKeys[i]] = "Adopted from " + name
	}
	if err := applyManifest(dir, b, m, false, descs); err != nil {
		return rollback(dir, b, nil, ExitFail, err)
	}
	genLine, _, err := applyGen(dir, b, m)
	if err != nil {
		return rollback(dir, b, nil, ExitFail, err)
	}

	// Second pass: rewrite the kept names' reads from the original bytes.
	gatedPkgs := map[string]bool{}
	for _, rel := range files {
		lf, ok := moduleFile(mod, rel)
		if !ok {
			return rollback(dir, b, nil, ExitFail, fmt.Errorf("toggle read in %s is not a module file", rel))
		}
		keptReads := []rewrite.AdoptRead{}
		for _, r := range perFile[rel] {
			if len(skippedBy[r.Name]) == 0 {
				keptReads = append(keptReads, r)
			}
		}
		if len(keptReads) == 0 {
			continue
		}
		gatedPkgs[lf.PkgPath] = true
		pathName := filepath.Join(dir, rel)
		src, err := os.ReadFile(pathName)
		if err != nil {
			return rollback(dir, b, nil, ExitFail, fmt.Errorf("read %s: %w", rel, err))
		}
		edited, _, err := rewrite.AdoptFile(src, keptReads, flagsPath, pkgOf(mod, lf.PkgPath, imports))
		if err != nil {
			return rollback(dir, b, nil, ExitFail, fmt.Errorf("adopt %s: %w", rel, err))
		}
		if !bytes.Equal(src, edited) {
			if err := b.record(pathName); err != nil {
				return rollback(dir, b, nil, ExitFail, err)
			}
			mode := b.modes[pathName]
			if mode == 0 {
				mode = 0o644
			}
			if err := os.WriteFile(pathName, edited, mode); err != nil {
				return rollback(dir, b, nil, ExitFail, fmt.Errorf("write %s: %w", rel, err))
			}
		}
	}

	// flags.Setup() in every main that reaches an adopted site, as in apply.
	setupLines, _, err := applyBootstrap(dir, b, mod, gatedPkgs, flagsPath, imports)
	if err != nil {
		return rollback(dir, b, nil, ExitFail, err)
	}

	// Idempotence (as in apply): when nothing changed, stop without steps 6-8.
	if len(b.originals) == 0 && len(b.created) == 0 {
		fmt.Println("nothing to adopt: " + strings.Join(kept, ", ") + " already adopted")
		return ExitOK
	}

	// Output, in spec 6.7's order: the adopted lines, the generated line, the
	// added lines, then the verified and committed lines as in apply.
	for i, name := range kept {
		unit := "reads"
		if len(byName[name].Reads) == 1 {
			unit = "read"
		}
		fmt.Printf("adopted %s as %s: %d %s\n", name, keptKeys[i], len(byName[name].Reads), unit)
	}
	fmt.Println(genLine)
	for _, line := range setupLines {
		fmt.Println(line)
	}

	// Record go.mod and go.sum before step 6 changes them (as in apply).
	for _, name := range []string{"go.mod", "go.sum"} {
		if err := b.record(filepath.Join(dir, name)); err != nil {
			return rollback(dir, b, nil, ExitFail, err)
		}
	}

	// Step 6: add the dependencies the generated code needs.
	if err := applyStep6(dir, cfg.OFREP()); err != nil {
		return rollback(dir, b, nil, ExitFail, err)
	}

	// Step 7: verify unless --no-verify, or an explicit commands = [].
	verified := false
	commands := verifyCommandsOf(cfg)
	if opts.noVerify || len(commands) == 0 {
		warnf("verification skipped")
	} else {
		line, err := applyStep7(dir, commands)
		if err != nil {
			return rollback(dir, b, nil, ExitVerify, err)
		}
		verified = true
		fmt.Println(line)
	}

	// Step 8: commit on the flagwire/adopt- branch unless --no-commit.
	if !opts.noCommit {
		cs := &commitState{}
		line, _, _, err := commitStep(dir, b, adoptSubject(kept), keptKeys, append([]string{"adopt"}, keptKeys...), commands, verified, cs)
		if err != nil {
			return rollback(dir, b, cs, ExitFail, err)
		}
		fmt.Println(line)
	}
	return ExitOK
}

// adoptSubject is adopt's commit subject (spec 6.7): the names joined by
// ", ", singular for one name, plural for several.
func adoptSubject(names []string) string {
	subject := "feat(flags): adopt " + strings.Join(names, ", ")
	if len(names) == 1 {
		subject += " as a feature flag"
	} else {
		subject += " as feature flags"
	}
	return subject
}
