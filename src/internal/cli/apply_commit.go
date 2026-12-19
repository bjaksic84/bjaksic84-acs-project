package cli

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gitx"
)

// applyStep8 runs step 8 of spec 6.5: commit the changes on a flagwire/
// branch. It stages only the files apply changed or created (go.mod and
// go.sum were recorded before step 6), commits with 6.5's message, and
// returns the exact output line `committed on branch <name>`, the branch's
// name and the commit's short sha (apply's --json document, spec 6.5).
//
// cs remembers what step 8 changed in git (the start branch, the branch it
// switched to, the staged files) so a rollback can undo it when step 8 fails
// (spec 6.5). It is filled even on the way to a failure.
func applyStep8(dir string, b *backup, keys, verifyCommands []string, verified bool, cs *commitState) (string, string, string, error) {
	return commitStep(dir, b, gateSubject(keys), keys, keys, verifyCommands, verified, cs)
}

// commitStep is the git work of step 8 shared by apply and adopt (spec 6.5
// and 6.7): stage the changed files, switch to the branch named by
// ResolveCommitBranch, commit with the given subject and the Flags, Verified
// and Generated-by trailers, and return the exact output line
// `committed on branch <name>`, the branch's name and the commit's short sha.
//
// cs remembers what step 8 changed in git (the start branch, the branch it
// switched to, the staged files) so a rollback can undo it when step 8 fails
// (spec 6.5). It is filled even on the way to a failure.
func commitStep(dir string, b *backup, subject string, keys, branchKeys, verifyCommands []string, verified bool, cs *commitState) (string, string, string, error) {
	files := changedFiles(b, dir)
	cs.files = files
	current, err := gitx.Current(dir)
	if err != nil {
		return "", "", "", err
	}
	cs.start = current
	branch, err := gitx.ResolveCommitBranch(dir, current, branchKeys)
	if err != nil {
		return "", "", "", err
	}
	cs.branch = branch
	if branch != current {
		// git checkout -b keeps the index, so the branch may come first.
		if err := gitx.CheckoutBranch(dir, branch); err != nil {
			return "", "", "", err
		}
		cs.onBranch = true
	}
	if err := gitx.Stage(dir, files); err != nil {
		return "", "", "", err
	}
	sha, err := gitx.Commit(dir, commitMessageBody(subject, keys, verifyCommands, verified), files)
	if err != nil {
		return "", "", "", err
	}
	return "committed on branch " + branch, branch, sha, nil
}

// changedFiles returns the repo-relative paths of the files apply changed
// or created (spec 6.5 Commit: stage only those), sorted. Created
// directories are skipped: only the files in them are staged. So is a file
// recorded as created that never appeared (go.sum, say, if step 6 had
// nothing to add): git add would fail on it.
func changedFiles(b *backup, dir string) []string {
	seen := map[string]bool{}
	var files []string
	add := func(p string) {
		if seen[p] {
			return
		}
		seen[p] = true
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			rel = p
		}
		files = append(files, rel)
	}
	for p := range b.originals {
		add(p)
	}
	for _, p := range b.created {
		if info, err := os.Stat(p); err != nil || info.IsDir() {
			continue
		}
		add(p)
	}
	sort.Strings(files)
	return files
}

// gateSubject is apply's commit subject (spec 6.5): singular for one key,
// plural for several, keys joined by ", ".
func gateSubject(keys []string) string {
	subject := "feat(flags): gate " + strings.Join(keys, ", ") + " behind "
	if len(keys) == 1 {
		subject += "a feature flag"
	} else {
		subject += "feature flags"
	}
	return subject
}

// commitMessage builds 6.5's commit message: gateSubject, then the Flags,
// Verified and Generated-by lines.
func commitMessage(keys, verifyCommands []string, verified bool) string {
	return commitMessageBody(gateSubject(keys), keys, verifyCommands, verified)
}

// commitMessageBody is a commit's trailers after its subject: the Flags,
// Verified and Generated-by lines (spec 6.5, shared by adopt). The Flags
// line is omitted when there are no keys (spec 7.6, provider add).
func commitMessageBody(subject string, keys, verifyCommands []string, verified bool) string {
	verifiedLine := "skipped"
	if verified {
		verifiedLine = strings.Join(verifyCommands, " && ")
	}
	lines := []string{subject, ""}
	if len(keys) > 0 {
		lines = append(lines, "Flags: "+strings.Join(keys, ", "))
	}
	lines = append(lines, "Verified: "+verifiedLine, "Generated-by: flagwire "+Version)
	return strings.Join(lines, "\n")
}
