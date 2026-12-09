// Package gitx runs the git commands flagwire needs (spec 9.1).
package gitx

import (
	"fmt"
	"os/exec"
	"strings"
)

// run runs `git <args...>` in dir and returns its combined output.
func run(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// tailLines returns the last n lines of s.
func tailLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// Current returns the current branch name, or "" when HEAD is detached.
func Current(dir string) (string, error) {
	out, err := run(dir, "branch", "--show-current")
	if err != nil {
		return "", fmt.Errorf("git branch --show-current: %w\n%s", err, tailLines(out, 30))
	}
	return strings.TrimSpace(out), nil
}

// HasBranch reports whether a local branch with the exact name exists.
func HasBranch(dir, name string) (bool, error) {
	out, err := run(dir, "branch", "--list", name)
	if err != nil {
		return false, fmt.Errorf("git branch --list %s: %w\n%s", name, err, tailLines(out, 30))
	}
	return strings.TrimSpace(out) != "", nil
}

// CheckoutBranch creates and switches to branch name. It fails when the
// branch already exists.
func CheckoutBranch(dir, name string) error {
	out, err := run(dir, "checkout", "-b", name)
	if err != nil {
		return fmt.Errorf("git checkout -b %s: %w\n%s", name, err, tailLines(out, 30))
	}
	return nil
}

// Stage adds files to the index. An empty list is a no-op: `git add --`
// with no paths would stage everything. The files are apply's own, so a
// .gitignore entry doesn't keep one out: the gated code imports the
// generated package, and a commit without it wouldn't build (-f).
func Stage(dir string, files []string) error {
	if len(files) == 0 {
		return nil
	}
	args := append([]string{"add", "-f", "--"}, files...)
	out, err := run(dir, args...)
	if err != nil {
		return fmt.Errorf("git add: %w\n%s", err, tailLines(out, 30))
	}
	return nil
}

// Commit commits files, and only them, with message and returns the short
// sha of the new commit. Anything else in the index, such as changes the
// user staged before apply ran with --allow-dirty, stays staged and out of
// the commit (git commit --only). The files must be in the index already
// (Stage).
func Commit(dir, message string, files []string) (string, error) {
	if len(files) == 0 {
		return "", fmt.Errorf("git commit: no files to commit")
	}
	args := append([]string{"commit", "-m", message, "--only", "--"}, files...)
	out, err := run(dir, args...)
	if err != nil {
		return "", fmt.Errorf("git commit: %w\n%s", err, tailLines(out, 30))
	}
	sha, err := run(dir, "rev-parse", "--short", "HEAD")
	if err != nil {
		return "", fmt.Errorf("git rev-parse HEAD: %w\n%s", err, tailLines(sha, 30))
	}
	return strings.TrimSpace(sha), nil
}

// ResolveCommitBranch returns the branch to commit on (spec 6.5 Commit):
// the current branch when it starts with "flagwire/", else a new
// "flagwire/<key1>-<key2>..." branch (keys in argument order) with -2, -3
// ... appended until the name is free.
func ResolveCommitBranch(dir, current string, keys []string) (string, error) {
	if strings.HasPrefix(current, "flagwire/") {
		return current, nil
	}
	base := "flagwire/" + strings.Join(keys, "-")
	for i := 0; ; i++ {
		name := base
		if i > 0 {
			name = fmt.Sprintf("%s-%d", base, i+1)
		}
		exists, err := HasBranch(dir, name)
		if err != nil {
			return "", err
		}
		if !exists {
			return name, nil
		}
	}
}
