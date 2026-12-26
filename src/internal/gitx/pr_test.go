package gitx

import (
	"os/exec"
	"strings"
	"testing"
)

func TestPRRepo(t *testing.T) {
	cases := []struct {
		name     string
		url      string
		owner    string
		nameWant string
		errHas   []string
		errLacks []string
	}{
		{
			name:     "https",
			url:      "https://github.com/octo/shop",
			owner:    "octo",
			nameWant: "shop",
		},
		{
			name:     "https with .git",
			url:      "https://github.com/octo/shop.git",
			owner:    "octo",
			nameWant: "shop",
		},
		{
			name:     "git@ scp",
			url:      "git@github.com:octo/shop",
			owner:    "octo",
			nameWant: "shop",
		},
		{
			name:     "git@ scp with .git",
			url:      "git@github.com:octo/shop.git",
			owner:    "octo",
			nameWant: "shop",
		},
		{
			name:     "https with credentials that is not github.com",
			url:      "https://user:secret@gitlab.com/group/proj",
			errHas:   []string{`remote "origin" (https://gitlab.com/group/proj) is not a GitHub repository`},
			errLacks: []string{"secret", "user:"},
		},
		{
			name:   "plain https on another host",
			url:    "https://example.com/a/b",
			errHas: []string{`remote "origin" (https://example.com/a/b) is not a GitHub repository`},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := newRepo(t)
			mustGit(t, dir, "remote", "add", "origin", tc.url)
			owner, name, err := PRRepo(dir, "origin")
			if tc.errHas != nil {
				if err == nil {
					t.Fatalf("want an error, got %q/%q", owner, name)
				}
				for _, want := range tc.errHas {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("error %q lacks %q", err, want)
					}
				}
				for _, notWant := range tc.errLacks {
					if strings.Contains(err.Error(), notWant) {
						t.Errorf("error %q contains %q", err, notWant)
					}
				}
				return
			}
			if err != nil {
				t.Fatalf("PRRepo: %v", err)
			}
			if owner != tc.owner || name != tc.nameWant {
				t.Errorf("got %s/%s, want %s/%s", owner, name, tc.owner, tc.nameWant)
			}
		})
	}

	t.Run("no remote", func(t *testing.T) {
		dir := newRepo(t)
		if _, _, err := PRRepo(dir, "origin"); err == nil ||
			!strings.Contains(err.Error(), `no remote "origin"`) {
			t.Fatalf("want a no remote \"origin\" error")
		}
	})
}

// TestSanitizeURL checks spec 7.5: if the URL has ://, everything between
// :// and the last @ is dropped, and nothing else is.
func TestSanitizeURL(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{`https://user:secret@gitlab.com/group/proj`, `https://gitlab.com/group/proj`},
		{`https://oauth2:glpat%SECRET@gitlab.com/g/p.git`, `https://gitlab.com/g/p.git`},
		{`https://user@github.com/octo/shop.git`, `https://github.com/octo/shop.git`},
		{`https://u:p@ss@github.com/a/b.git`, `https://github.com/a/b.git`},
		{`https://user:pa ss@host/a/b.git`, `https://host/a/b.git`},
		{`ssh://git@example.com:2222/octo/shop.git`, `ssh://example.com:2222/octo/shop.git`},
		{`git@github.com:octo/shop.git`, `git@github.com:octo/shop.git`},
		{`https://github.com/octo/shop.git`, `https://github.com/octo/shop.git`},
		{`https://example.com/a/b`, `https://example.com/a/b`},
	}
	for _, tc := range cases {
		if got := sanitizeURL(tc.raw); got != tc.want {
			t.Errorf("sanitizeURL(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

// TestRefExists checks ref existence: local branches, branches that
// appear later, and refs that do not exist.
func TestRefExists(t *testing.T) {
	dir := newRepo(t)
	if !RefExists(dir, "main") {
		t.Fatal("main should exist")
	}
	if RefExists(dir, "nope") {
		t.Fatal("nope should not exist")
	}
	if RefExists(dir, "origin/main") {
		t.Fatal("origin/main should not exist without a remote")
	}
	mustGit(t, dir, "checkout", "-b", "dev")
	if !RefExists(dir, "dev") {
		t.Fatal("dev should exist")
	}
}

// TestPush pushes the branch to the remote and sets the upstream.
func TestPush(t *testing.T) {
	dir := newRepo(t)
	bare := t.TempDir()
	if out, err := exec.Command("git", "init", "--bare", bare).CombinedOutput(); err != nil {
		t.Fatalf("git init --bare: %v\n%s", err, out)
	}
	mustGit(t, dir, "remote", "add", "origin", bare)
	if err := Push(dir, "origin", "main"); err != nil {
		t.Fatalf("Push: %v", err)
	}
	c := exec.Command("git", "cat-file", "-e", "refs/heads/main")
	c.Dir = bare
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("bare repo has no main after push: %v\n%s", err, out)
	}
	upstream, err := run(dir, "rev-parse", "--abbrev-ref", "@{upstream}")
	if err != nil {
		t.Fatalf("no upstream after push: %v\n%s", err, upstream)
	}
	if strings.TrimSpace(upstream) != "origin/main" {
		t.Fatalf("upstream = %q, want origin/main", upstream)
	}
	if err := Push(dir, "nope", "main"); err == nil {
		t.Fatal("Push to an unknown remote should fail")
	}
}

func mustGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}
