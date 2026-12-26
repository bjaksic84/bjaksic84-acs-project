package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/auth"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/config"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gen"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/github"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gitx"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/manifest"
)

// prFlags registers pr's flags (spec 7.5).
func prFlags(fs *flag.FlagSet) {
	registerDir(fs)
	fs.String("remote", "origin", "the git remote to push to (default: origin)")
	fs.String("repo", "", "GitHub repository as OWNER/NAME (default: parsed from the remote's fetch URL)")
	fs.String("base", "", "the base branch (default: the repository's default branch)")
	fs.Bool("draft", false, "open the pull request as a draft")
}

// prSite is one scanned use of a flag, before it becomes a file:line string.
type prSite struct {
	file string
	line int
}

// runPR opens a pull request for the flags this branch added (spec 7.5).
func runPR(fs *flag.FlagSet, args []string) int {
	dir := fs.Lookup("dir").Value.String()
	remote := fs.Lookup("remote").Value.String()
	repo := fs.Lookup("repo").Value.String()
	baseFlag := fs.Lookup("base").Value.String()
	draft := fs.Lookup("draft").Value.String() == "true"

	// Preconditions (spec 7.5), in order: a token, a flagwire/ branch, a
	// clean tree outside .flagwire/.
	token, err := auth.Token()
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	if token == "" {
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

	// OWNER and NAME: --repo, else parsed from the remote's fetch URL.
	var owner, name string
	if repo != "" {
		parts := strings.Split(repo, "/")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return failf(ExitFail, "bad --repo %q; want OWNER/NAME", repo)
		}
		owner, name = parts[0], parts[1]
	} else {
		owner, name, err = gitx.PRRepo(dir, remote)
		if err != nil {
			return failf(ExitFail, "%v; pass --repo OWNER/NAME", err)
		}
	}

	client := github.New(token, os.Getenv("FLAGWIRE_GITHUB_API_URL"))

	// The base branch: --base, else the repository's default branch,
	// else main when the answer has none (spec 7.5).
	base := baseFlag
	if base == "" {
		base, err = client.DefaultBranch(owner, name)
		if err != nil {
			return failf(ExitFail, "default branch of %s/%s: %v; pass --base BRANCH", owner, name, err)
		}
		if base == "" {
			base = "main"
		}
	}

	// The branch's commits (spec 7.5): remote/base if that ref exists,
	// the local base otherwise, else every commit reachable from HEAD.
	revs := "HEAD"
	if gitx.RefExists(dir, remote+"/"+base) {
		revs = remote + "/" + base + "..HEAD"
	} else if gitx.RefExists(dir, base) {
		revs = base + "..HEAD"
	}
	msgs, err := gitx.Log(dir, revs)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	var commits []prCommit
	for _, body := range msgs {
		if c := parseCommit(body); c != nil {
			commits = append(commits, *c)
		}
	}
	if len(commits) == 0 {
		return failf(ExitFail, "no flagwire flags on %s", branch)
	}
	newest := commits[0]

	// The flags: the union of the flagwire commits' Flags: trailers,
	// without the keys flags.json no longer has (spec 7.5).
	set := map[string]bool{}
	for _, c := range commits {
		for _, k := range c.flags {
			set[k] = true
		}
	}
	m, err := manifest.Load(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	keys := make([]string, 0, len(set))
	for k := range set {
		if _, ok := m.Flags[k]; ok {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return failf(ExitFail, "no flagwire flags on %s", branch)
	}

	// One row per flag: the manifest's defaultValue as on or off, the
	// environment variable, and the scanned flagwire uses (spec 7.5).
	cfg, err := config.Load(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	if cfg.EnvPrefix == "" {
		cfg.EnvPrefix = "FLAG_"
	}
	_, doc, err := freshScan(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	sites := map[string][]prSite{}
	for _, f := range doc.Flags {
		if f.SDK != "flagwire" {
			continue
		}
		for _, u := range f.Uses {
			sites[f.Key] = append(sites[f.Key], prSite{file: u.File, line: u.Line})
		}
	}
	var flags []prFlag
	for _, key := range keys {
		dv, err := defaultValue(m.Flags[key])
		if err != nil {
			return failf(ExitFail, "decode flag %q: %v", key, err)
		}
		def := defaultText(dv)
		list := sites[key]
		sort.Slice(list, func(i, j int) bool {
			if list[i].file != list[j].file {
				return list[i].file < list[j].file
			}
			return list[i].line < list[j].line
		})
		strs := make([]string, len(list))
		for i, s := range list {
			strs[i] = fmt.Sprintf("%s:%d", s.file, s.line)
		}
		flags = append(flags, prFlag{
			key:     key,
			def:     def,
			envName: gen.EnvName(key, cfg.EnvPrefix),
			sites:   strs,
		})
	}

	body := prBody(flags, newest.verified, newest.version)

	// Push the branch, then open the pull request (spec 7.5).
	if err := gitx.Push(dir, remote, branch); err != nil {
		return failf(ExitFail, "%v", err)
	}
	url, err := client.CreatePull(owner, name, newest.subject, branch, base, body, draft)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	fmt.Printf("opened %s\n", url)
	return ExitOK
}

// defaultValue returns a manifest entry's defaultValue as raw JSON (spec 7.5).
func defaultValue(entry json.RawMessage) (json.RawMessage, error) {
	var e struct {
		DefaultValue json.RawMessage `json:"defaultValue"`
	}
	if err := json.Unmarshal(entry, &e); err != nil {
		return nil, fmt.Errorf("decode defaultValue: %w", err)
	}
	return e.DefaultValue, nil
}
