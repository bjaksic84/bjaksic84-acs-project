package gitx

import (
	"fmt"
	"net/url"
	"os/exec"
	"strings"
)

// PRRepo returns the OWNER and NAME of the GitHub repository behind dir's
// remote, parsed from the remote's fetch URL (spec 7.5). The error message
// never contains a user name or password from the URL.
func PRRepo(dir, remote string) (owner, name string, err error) {
	raw, err := remoteURL(dir, remote)
	if err != nil {
		return "", "", err
	}
	owner, name, ok := parseGitHubURL(raw)
	if !ok {
		return "", "", fmt.Errorf("remote %q (%s) is not a GitHub repository", remote, sanitizeURL(raw))
	}
	return owner, name, nil
}

// CheckClean reports whether the working tree is clean outside .flagwire/,
// untracked files included (spec 7.5).
func CheckClean(dir string) error {
	out, err := run(dir, "status", "--porcelain", "--untracked-files=normal")
	if err != nil {
		return fmt.Errorf("check working tree: %w\n%s", err, tailLines(out, 30))
	}
	for _, line := range strings.Split(out, "\n") {
		if len(line) < 4 {
			continue
		}
		p := line[3:]
		if p == ".flagwire" || strings.HasPrefix(p, ".flagwire/") {
			continue
		}
		return fmt.Errorf("working tree has uncommitted changes; commit or stash them")
	}
	return nil
}

// Log returns the commit messages of the range revs, newest first, each
// with its trailers intact (spec 7.5).
func Log(dir, revs string) ([]string, error) {
	cmd := exec.Command("git", "log", "--format=%B%x01", revs)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git log: %w\n%s", err, tailLines(string(out), 30))
	}
	msgs := strings.Split(string(out), "\x01")
	if len(msgs) > 0 && msgs[len(msgs)-1] == "" {
		msgs = msgs[:len(msgs)-1]
	}
	return msgs, nil
}

// remoteURL returns the fetch URL of remote in dir.
func remoteURL(dir, remote string) (string, error) {
	cmd := exec.Command("git", "remote", "get-url", remote)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("no remote %q", remote)
	}
	return strings.TrimSpace(string(out)), nil
}

// parseGitHubURL extracts OWNER and NAME from a GitHub remote URL, the
// https and git@ shapes, with or without a trailing .git.
func parseGitHubURL(raw string) (owner, name string, ok bool) {
	if rest, found := strings.CutPrefix(raw, "git@github.com:"); found {
		return splitRepoPath(rest)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != "github.com" {
		return "", "", false
	}
	return splitRepoPath(strings.TrimPrefix(u.Path, "/"))
}

// splitRepoPath splits OWNER/NAME from a repository path with an optional
// .git suffix.
func splitRepoPath(path string) (owner, name string, ok bool) {
	parts := strings.Split(path, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	name = strings.TrimSuffix(parts[1], ".git")
	if name == "" {
		return "", "", false
	}
	return parts[0], name, true
}

// sanitizeURL removes a user name and password from raw for error
// messages (spec 7.5): if raw has ://, drop everything between :// and
// the last @.
func sanitizeURL(raw string) string {
	scheme, rest, ok := strings.Cut(raw, "://")
	if !ok {
		return raw
	}
	if i := strings.LastIndex(rest, "@"); i != -1 {
		return scheme + "://" + rest[i+1:]
	}
	return raw
}

// RefExists reports whether rev names a commit in the repository at dir.
func RefExists(dir, rev string) bool {
	_, err := run(dir, "rev-parse", "--verify", "--quiet", rev)
	return err == nil
}

// Push pushes branch to remote, setting the upstream (spec 7.5).
func Push(dir, remote, branch string) error {
	out, err := run(dir, "push", "-u", remote, branch)
	if err != nil {
		return fmt.Errorf("git push: %w\n%s", err, tailLines(out, 30))
	}
	return nil
}
