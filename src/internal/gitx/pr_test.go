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

func mustGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}
