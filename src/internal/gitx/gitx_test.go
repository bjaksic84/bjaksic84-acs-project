package gitx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// newRepo creates a temp git repo on branch main with one commit and a
// local identity, so commits work without host configuration.
func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	must := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	must("init", "-b", "main")
	must("config", "user.name", "flagwire test")
	must("config", "user.email", "test@example.com")
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	must("add", "a.txt")
	must("commit", "-m", "initial")
	return dir
}

func TestCurrent(t *testing.T) {
	dir := newRepo(t)
	got, err := Current(dir)
	if err != nil {
		t.Fatalf("Current: %v", err)
	}
	if got != "main" {
		t.Fatalf("Current = %q, want main", got)
	}
}

func TestHasBranch(t *testing.T) {
	dir := newRepo(t)
	cases := []struct {
		name string
		want bool
	}{
		{"main", true},
		{"nope", false},
		// The pattern is exact: main must not match main-2.
		{"main-2", false},
	}
	for _, tc := range cases {
		got, err := HasBranch(dir, tc.name)
		if err != nil {
			t.Fatalf("HasBranch(%q): %v", tc.name, err)
		}
		if got != tc.want {
			t.Fatalf("HasBranch(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestResolveCommitBranch(t *testing.T) {
	dir := newRepo(t)
	cases := []struct {
		current string
		keys    []string
		want    string
	}{
		{"main", []string{"admin"}, "flagwire/admin"},
		{"main", []string{"admin", "reports"}, "flagwire/admin-reports"},
		// A current flagwire/ branch is kept as-is.
		{"flagwire/admin", []string{"admin", "reports"}, "flagwire/admin"},
	}
	for i, tc := range cases {
		got, err := ResolveCommitBranch(dir, tc.current, tc.keys)
		if err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		if got != tc.want {
			t.Fatalf("case %d: got %q, want %q", i, got, tc.want)
		}
	}
	// A taken name gets -2, then -3.
	mustBranch := func(name string) {
		t.Helper()
		cmd := exec.Command("git", "branch", name)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git branch %s: %v\n%s", name, err, out)
		}
	}
	mustBranch("flagwire/admin")
	got, err := ResolveCommitBranch(dir, "main", []string{"admin"})
	if err != nil || got != "flagwire/admin-2" {
		t.Fatalf("got %q (err %v), want flagwire/admin-2", got, err)
	}
	mustBranch("flagwire/admin-2")
	got, err = ResolveCommitBranch(dir, "main", []string{"admin"})
	if err != nil || got != "flagwire/admin-3" {
		t.Fatalf("got %q (err %v), want flagwire/admin-3", got, err)
	}
}

func TestStageEmptyIsANoOp(t *testing.T) {
	dir := newRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Stage(dir, nil); err != nil {
		t.Fatalf("Stage(nil): %v", err)
	}
	out, err := run(dir, "status", "--porcelain")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "M a.txt") {
		t.Fatalf("empty Stage staged nothing? status: %q", out)
	}
}

func TestCheckoutStageCommit(t *testing.T) {
	dir := newRepo(t)
	branch, err := ResolveCommitBranch(dir, "main", []string{"admin"})
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckoutBranch(dir, branch); err != nil {
		t.Fatal(err)
	}
	if got, _ := Current(dir); got != branch {
		t.Fatalf("Current = %q, want %q", got, branch)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("b\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("u\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Stage only a.txt: untracked.txt must stay out of the commit.
	if err := Stage(dir, []string{"a.txt"}); err != nil {
		t.Fatal(err)
	}
	msg := "feat(flags): gate admin behind a feature flag\n\nFlags: admin"
	sha, err := Commit(dir, msg)
	if err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if sha == "" {
		t.Fatal("empty sha")
	}
	out, err := run(dir, "log", "-1", "--format=%B")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, msg) {
		t.Fatalf("commit message:\n%s", out)
	}
	out, err = run(dir, "status", "--porcelain")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "?? untracked.txt") {
		t.Fatalf("untracked file was staged: %q", out)
	}
}
