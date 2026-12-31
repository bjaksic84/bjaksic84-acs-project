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
	sha, err := Commit(dir, msg, []string{"a.txt"})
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

// TestCommitOnlyItsFiles: a change the user staged before apply (possible
// with --allow-dirty) stays staged and out of apply's commit.
func TestCommitOnlyItsFiles(t *testing.T) {
	dir := newRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "user.txt"), []byte("the user's\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := run(dir, "add", "user.txt"); err != nil {
		t.Fatalf("git add: %v\n%s", err, out)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("apply's\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Stage(dir, []string{"a.txt"}); err != nil {
		t.Fatal(err)
	}
	if _, err := Commit(dir, "feat(flags): gate admin behind a feature flag", []string{"a.txt"}); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	out, err := run(dir, "diff-tree", "--no-commit-id", "--name-only", "-r", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(out); got != "a.txt" {
		t.Fatalf("commit holds %q, want only a.txt", got)
	}
	out, err = run(dir, "status", "--porcelain")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "A  user.txt") {
		t.Fatalf("user.txt should still be staged: %q", out)
	}
}

// TestStageIgnoredFile: a file apply created under a .gitignore'd path is
// still staged and committed, so the commit builds.
func TestStageIgnoredFile(t *testing.T) {
	dir := newRepo(t)
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("gen/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "gen"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "gen", "flags.go"), []byte("package gen\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	files := []string{".gitignore", filepath.Join("gen", "flags.go")}
	if err := Stage(dir, files); err != nil {
		t.Fatalf("Stage: %v", err)
	}
	if _, err := Commit(dir, "feat(flags): gate gen behind a feature flag", files); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	out, err := run(dir, "diff-tree", "--no-commit-id", "--name-only", "-r", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "gen/flags.go") {
		t.Fatalf("commit holds %q, want gen/flags.go in it", out)
	}
}

func TestCommitNoFiles(t *testing.T) {
	if _, err := Commit(newRepo(t), "nothing", nil); err == nil {
		t.Fatal("Commit with no files succeeded")
	}
}

// TestCheckApplyPreconditions covers the spec 6.5 git preconditions:
// outside a git repository apply needs --no-commit, even with
// --allow-dirty; inside a repository without --allow-dirty the tree must
// be clean outside .flagwire/, and untracked files count whatever the
// user's git config says.
func TestCheckApplyPreconditions(t *testing.T) {
	plain := t.TempDir()
	if err := CheckApplyPreconditions(plain, false, false); err == nil || !strings.Contains(err.Error(), "outside a git repository") {
		t.Fatalf("no repo, no --no-commit: %v", err)
	}
	if err := CheckApplyPreconditions(plain, false, true); err != nil {
		t.Fatalf("no repo with --no-commit: %v", err)
	}
	// --allow-dirty does not lift the outside-repo rule.
	if err := CheckApplyPreconditions(plain, true, false); err == nil || !strings.Contains(err.Error(), "outside a git repository") {
		t.Fatalf("no repo with --allow-dirty: %v", err)
	}

	repo := newRepo(t)
	if err := CheckApplyPreconditions(repo, false, false); err != nil {
		t.Fatalf("clean repo: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(repo, ".flagwire"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, ".flagwire", "scan.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CheckApplyPreconditions(repo, false, false); err != nil {
		t.Fatalf(".flagwire/ is ignored: %v", err)
	}
	if err := os.WriteFile(filepath.Join(repo, "extra.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := CheckApplyPreconditions(repo, false, false); err == nil || !strings.Contains(err.Error(), "working tree has uncommitted changes") {
		t.Fatalf("untracked file: %v", err)
	}
	if err := CheckApplyPreconditions(repo, true, false); err != nil {
		t.Fatalf("--allow-dirty skips the clean-tree check: %v", err)
	}
	// The untracked file still counts when the user's git config hides it.
	if out, err := run(repo, "config", "status.showUntrackedFiles", "no"); err != nil {
		t.Fatalf("git config: %v\n%s", err, out)
	}
	if err := CheckApplyPreconditions(repo, false, false); err == nil || !strings.Contains(err.Error(), "working tree has uncommitted changes") {
		t.Fatalf("untracked file hidden by user config must still count: %v", err)
	}
}

// TestCleanTreeWithWarning: a git warning on stderr must not make a clean
// tree dirty, and a git failure is reported with its stderr (D-072).
func TestCleanTreeWithWarning(t *testing.T) {
	dir := newRepo(t)
	loop := filepath.Join(t.TempDir(), "loop")
	if err := os.Symlink(loop, loop); err != nil {
		t.Fatal(err)
	}
	if out, err := run(dir, "config", "core.excludesFile", loop); err != nil {
		t.Fatalf("git config: %v\n%s", err, out)
	}
	if err := CheckApplyPreconditions(dir, false, false); err != nil {
		t.Fatalf("clean tree with a git warning: %v", err)
	}
	if err := CheckClean(dir); err != nil {
		t.Fatalf("CheckClean with a git warning: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "index"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for name, err := range map[string]error{
		"CheckApplyPreconditions": CheckApplyPreconditions(dir, false, false),
		"CheckClean":              CheckClean(dir),
	} {
		if err == nil || !strings.Contains(err.Error(), "check working tree") || !strings.Contains(err.Error(), "index file") {
			t.Fatalf("%s with a bad index: %v", name, err)
		}
	}
}
