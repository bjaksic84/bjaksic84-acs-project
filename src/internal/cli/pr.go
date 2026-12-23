package cli

import (
	"flag"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/auth"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gitx"
)

// prFlags registers pr's flags (spec 7.5).
func prFlags(fs *flag.FlagSet) {
	registerDir(fs)
	fs.String("remote", "origin", "the git remote to push to (default: origin)")
	fs.String("repo", "", "GitHub repository as OWNER/NAME (default: parsed from the remote's fetch URL)")
	fs.String("base", "", "the base branch (default: the repository's default branch)")
	fs.Bool("draft", false, "open the pull request as a draft")
}

// runPR opens a pull request for the flags this branch added (spec 7.5).
func runPR(fs *flag.FlagSet, args []string) int {
	dir := fs.Lookup("dir").Value.String()

	// Preconditions (spec 7.5), in order: a token, a flagwire/ branch, a
	// clean tree outside .flagwire/.
	if auth.Token() == "" {
		return failf(ExitFail, "not logged in to github; run flagwire auth login github")
	}
	branch, err := gitx.Current(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	if !strings.HasPrefix(branch, "flagwire/") {
		return failf(ExitFail, "not on a flagwire branch")
	}
	if err := gitx.CheckClean(dir); err != nil {
		return failf(ExitFail, "%v", err)
	}
	return failf(ExitFail, "pr is not implemented yet")
}
