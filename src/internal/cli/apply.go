package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gen"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gitx"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/manifest"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// applyCommand assembles apply's command entry (spec 6.5). A fresh options
// struct is bound to both the flag registration and the handler.
func applyCommand() command {
	opts := &applyOptions{}
	return command{
		name:        "apply",
		desc:        "apply a proposed feature to the code",
		flags:       func(fs *flag.FlagSet) { applyFlags(fs, opts) },
		needsModule: true,
		needsInit:   true,
		run: func(fs *flag.FlagSet, args []string) int {
			return runApply(fs, args, opts)
		},
	}
}

// stopAfterStep5, when set by a unit test, makes apply stop after step 5's
// output lines with the not-implemented message, before step 6's go get.
// It keeps the offline unit tests offline (PLAN S7e); production leaves it
// false.
var stopAfterStep5 bool

// applyOptions holds apply's flag values (spec 6.5).
type applyOptions struct {
	json       bool
	noVerify   bool
	noCommit   bool
	allowDirty bool
	key        keyFlag
	candidates stringList
}

// applyFlags registers apply's flags (spec 6.5).
func applyFlags(fs *flag.FlagSet, opts *applyOptions) {
	registerDir(fs)
	fs.BoolVar(&opts.json, "json", false, "print the result as JSON")
	fs.BoolVar(&opts.noVerify, "no-verify", false, "skip verification")
	fs.BoolVar(&opts.noCommit, "no-commit", false, "do not commit the changes")
	fs.BoolVar(&opts.allowDirty, "allow-dirty", false, "apply even if the working tree has uncommitted changes")
	fs.Var(&opts.key, "key", "the flag key for the --candidate form")
	fs.Var(&opts.candidates, "candidate", "a candidate id from a fresh scan (repeatable)")
}

// stringList is a flag value that accumulates every occurrence of a
// repeatable string flag in order.
type stringList []string

func (l *stringList) String() string { return strings.Join(*l, ", ") }

func (l *stringList) Set(v string) error {
	*l = append(*l, v)
	return nil
}

// keyFlag records the --key flag's value and whether it was given at all.
// `--key ""` is a key like any other (spec 6.5), so it must not be confused
// with the absence of --key.
type keyFlag struct {
	value string
	set   bool
}

func (k *keyFlag) String() string { return k.value }

func (k *keyFlag) Set(v string) error {
	k.value = v
	k.set = true
	return nil
}

// runApply checks apply's preconditions (spec 6.5) in order and, once they
// all pass, runs steps 1 to 8: the edits, then go get, verification and the
// commit, or the nothing-to-apply line when the edits change nothing.
func runApply(fs *flag.FlagSet, args []string, opts *applyOptions) int {
	dir := fs.Lookup("dir").Value.String()

	keys := args
	if opts.key.set {
		if len(args) > 0 {
			return failf(ExitUsage, "apply takes either KEY arguments or --key, not both")
		}
		if len(opts.candidates) == 0 {
			return failf(ExitUsage, "apply --key requires at least one --candidate")
		}
		keys = []string{opts.key.value}
	} else {
		if len(opts.candidates) > 0 {
			return failf(ExitUsage, "apply --candidate requires --key")
		}
		if len(keys) == 0 {
			return failf(ExitUsage, "apply requires at least one KEY, or --key with --candidate")
		}
	}

	// 2. Every positional KEY is in the proposals (spec 6.5). The --key form's
	// key may be new; when it names an existing feature the feature-shape
	// checks below still apply to it.
	feats, err := loadProposals(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	featureByKey := map[string]scan.Feature{}
	for _, f := range feats {
		featureByKey[f.Key] = f
	}
	for _, key := range keys {
		if !opts.key.set {
			if _, ok := featureByKey[key]; !ok {
				return failf(ExitUsage, "unknown feature %q; run flagwire propose", key)
			}
		}
	}

	// 2. Feature shape checks (spec 6.5): toggles-only features must go
	// through adopt; features with both are gated, with a note. These apply to
	// every key that names an existing feature, including the --key form's.
	for _, key := range keys {
		f, ok := featureByKey[key]
		if !ok {
			continue
		}
		if len(f.Toggles) > 0 && len(f.Candidates) == 0 {
			return failf(ExitUsage, "feature %q has toggles but no candidates; run flagwire adopt %s",
				key, adoptArgs(key, f.Toggles))
		}
		if len(f.Toggles) > 0 && len(f.Candidates) > 0 {
			// With --json stdout holds only the JSON document (spec 4), so
			// the note goes to stderr instead.
			w := os.Stdout
			if opts.json {
				w = os.Stderr
			}
			fmt.Fprintf(w, "note: %s also has toggles; run flagwire adopt %s\n",
				key, adoptArgs(key, f.Toggles))
		}
	}

	// 2. Every --candidate id is in a fresh scan (spec 6.5), and a positional
	// key's proposed candidates still are. The scan is always taken: step 4
	// rewrites the sites from it.
	mod, doc, err := freshScan(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	known := map[string]bool{}
	for _, c := range doc.Candidates {
		known[c.ID] = true
	}
	for _, id := range opts.candidates {
		if !known[id] {
			return failf(ExitUsage, "unknown candidate %q", id)
		}
	}
	for _, key := range keys {
		if opts.key.set {
			continue
		}
		for _, id := range featureByKey[key].Candidates {
			if !known[id] {
				return failf(ExitFail, "candidate %q of feature %q is not in the fresh scan; run flagwire propose", id, key)
			}
		}
	}

	// 2. Every key of the manifest as apply will leave it names a Go
	// constant (spec 6.5, section 8).
	m, err := manifest.Load(dir)
	if err != nil {
		return failf(ExitFail, "flags.json is not a valid manifest: %s", err)
	}
	keysAfter := append(append([]string{}, m.Keys()...), keys...)
	// De-duplicate: the new keys may already be in the manifest.
	seen := map[string]bool{}
	unique := make([]string, 0, len(keysAfter))
	for _, k := range keysAfter {
		if !seen[k] {
			seen[k] = true
			unique = append(unique, k)
		}
	}
	if err := gen.ValidateKeys(unique); err != nil {
		return failf(ExitUsage, "%v", err)
	}

	// 3. Git preconditions (spec 6.5): outside a repository apply needs
	// --no-commit, even with --allow-dirty; inside one, without
	// --allow-dirty, the tree must be clean outside .flagwire/.
	if err := gitx.CheckApplyPreconditions(dir, opts.allowDirty, opts.noCommit); err != nil {
		return failf(ExitFail, "%v", err)
	}

	// flagwire.toml (spec 5.1), read before any change: an empty or blank
	// verify.commands entry is refused (exit 1). Shared with adopt.
	cfg, err := verifyPrecheck(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}

	// Steps 1-2 (spec 6.5): back up the files apply will change, and add each
	// missing key to flags.json.
	b := newBackup()
	descs := map[string]string{}
	for _, key := range keys {
		if f, ok := featureByKey[key]; ok {
			descs[key] = f.Description
			continue
		}
		// The --key form's key is not in the proposals: its description is
		// built from the given candidates, as in 6.4 rule 5. A job's
		// contribution is its target, not its empty path.
		var paths, jobTargets []string
		for _, c := range doc.Candidates {
			for _, id := range opts.candidates {
				if c.ID == id {
					if c.Kind == "job" {
						jobTargets = append(jobTargets, c.Target)
					} else {
						paths = append(paths, c.Path)
					}
				}
			}
		}
		descs[key] = scan.Describe(paths, jobTargets, nil)
	}
	if err := applyManifest(dir, b, m, true, descs); err != nil {
		return rollback(dir, b, nil, ExitFail, err)
	}

	// Step 3 (spec 6.5): regenerate the flags package from the manifest.
	// Its line prints after the `gated` lines (spec 6.5 Output).
	genLine, genPaths, err := applyGen(dir, b, m)
	if err != nil {
		return rollback(dir, b, nil, ExitFail, err)
	}

	// Step 4 (spec 6.5): gate every candidate site of every key. A
	// positional key's candidates are the ones propose recorded; the --key
	// form's are the ids given with --candidate.
	candIDs := map[string][]string{}
	for _, key := range keys {
		if opts.key.set {
			candIDs[key] = opts.candidates
		} else {
			candIDs[key] = featureByKey[key].Candidates
		}
	}
	flagsDir, err := flagsPackageDir(dir)
	if err != nil {
		return rollback(dir, b, nil, ExitFail, err)
	}
	flagsPath := path.Join(mod.Path, filepath.ToSlash(flagsDir))
	names := importNames(mod)
	report, err := applyGate(dir, b, mod, doc, keys, candIDs, flagsPath, names)
	if err != nil {
		return rollback(dir, b, nil, ExitFail, err)
	}

	// Step 5 (spec 6.5): flags.Setup() first in every main that reaches a
	// gated site, or the note when none does.
	setupLines, bootstrapPaths, err := applyBootstrap(dir, b, mod, report.gatedPkgs, flagsPath, names)
	if err != nil {
		return rollback(dir, b, nil, ExitFail, err)
	}

	// Idempotence (spec 6.5): when the steps changed nothing, print the
	// message and exit 0 without steps 6-8 or a commit. With --json the
	// message goes to stderr and the document is printed in its place
	// (spec 4: stdout holds only the JSON document).
	if len(b.originals) == 0 && len(b.created) == 0 {
		msg := "nothing to apply: " + strings.Join(keys, ", ") + " already gated"
		if opts.json {
			data, err := buildApplyJSON(doc, keys, candIDs, genPaths, bootstrapPaths, false, "", "")
			if err != nil {
				return rollback(dir, b, nil, ExitFail, err)
			}
			fmt.Fprintln(os.Stderr, msg)
			fmt.Println(string(data))
			return ExitOK
		}
		fmt.Println(msg)
		return ExitOK
	}

	if opts.json {
		// With --json stdout holds only the JSON document (spec 4): the
		// human lines go unprinted, and step 5's note goes to stderr.
		for _, line := range setupLines {
			if strings.HasPrefix(line, "note:") {
				fmt.Fprintln(os.Stderr, line)
			}
		}
	} else {
		// Output so far, in spec 6.5's order: the gated lines, the
		// generated line, then the added lines (or step 5's note).
		for _, line := range report.lines {
			fmt.Println(line)
		}
		fmt.Println(genLine)
		for _, line := range setupLines {
			fmt.Println(line)
		}
	}

	// Unit tests keep steps 1-5 offline (PLAN S7e): when they set
	// stopAfterStep5, apply stops here with the not-implemented message.
	if stopAfterStep5 {
		return failf(ExitFail, "apply is not implemented yet")
	}

	// Record go.mod and go.sum before step 6 changes them: they are in the
	// changed list (step 8 stages them) and in S8's rollback list.
	for _, name := range []string{"go.mod", "go.sum"} {
		if err := b.record(filepath.Join(dir, name)); err != nil {
			return rollback(dir, b, nil, ExitFail, err)
		}
	}

	// Step 6 (spec 6.5): add the dependencies the generated code needs.
	// A failure rolls back and exits 1 (spec 6.5 step 6).
	if err := applyStep6(dir, cfg.OFREP()); err != nil {
		return rollback(dir, b, nil, ExitFail, err)
	}

	// Step 7 (spec 6.5): verify unless --no-verify, or an explicit
	// commands = [] (spec 5.1), which warn instead.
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
		if !opts.json {
			fmt.Println(line)
		}
	}

	// Step 8 (spec 6.5): commit on the flagwire/ branch unless --no-commit.
	// The branch and short sha feed the --json document. A failure rolls
	// back through rollback(): the files are restored and unstaged, the
	// starting branch is restored and the created branch deleted (spec 6.5).
	branch := ""
	commit := ""
	if !opts.noCommit {
		cs := &commitState{}
		line, br, sha, err := applyStep8(dir, b, keys, commands, verified, cs)
		if err != nil {
			return rollback(dir, b, cs, ExitFail, err)
		}
		branch, commit = br, sha
		if !opts.json {
			fmt.Println(line)
		}
	}

	// With --json, the human lines above were suppressed (spec 4): print
	// the one JSON document in their place.
	if opts.json {
		data, err := buildApplyJSON(doc, keys, candIDs, genPaths, bootstrapPaths, verified, branch, commit)
		if err != nil {
			return failf(ExitFail, "%v", err)
		}
		fmt.Println(string(data))
	}
	return ExitOK
}

// loadProposals reads .flagwire/proposals.json (spec 6.4). A missing file is
// an empty proposal set: propose has not been run yet.
func loadProposals(dir string) ([]scan.Feature, error) {
	data, err := os.ReadFile(filepath.Join(dir, ".flagwire", "proposals.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read proposals: %w", err)
	}
	var doc scan.ProposalsDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse proposals: %w", err)
	}
	return doc.Features, nil
}

// freshScan loads the module and builds its scan report (spec 6.5).
func freshScan(dir string) (*load.Module, *scan.ScanDoc, error) {
	mod, err := load.Load(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("load module: %w", err)
	}
	doc, err := scan.BuildDoc(dir, mod)
	if err != nil {
		return nil, nil, err
	}
	return mod, &doc, nil
}

// toggleNames renders a list of toggle ids as their names, in the given
// order, without the env:/flag: prefix, joined with single spaces so they
// read as separate arguments to flagwire adopt (spec 6.5).
func toggleNames(ids []string) string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		names = append(names, strings.TrimPrefix(strings.TrimPrefix(id, "env:"), "flag:"))
	}
	return strings.Join(names, " ")
}

// adoptArgs renders the <ARGS> of `flagwire adopt` naming key's toggles:
// `--key <key> <NAME>` for one toggle, the names alone for several, since
// `adopt --key` takes one name (spec 6.5).
func adoptArgs(key string, ids []string) string {
	if len(ids) == 1 {
		return "--key " + key + " " + toggleNames(ids)
	}
	return toggleNames(ids)
}
