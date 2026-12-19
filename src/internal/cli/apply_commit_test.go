package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gitx"
)

func TestCommitMessage(t *testing.T) {
	cases := []struct {
		name     string
		keys     []string
		cmds     []string
		verified bool
		want     string
	}{
		{
			name:     "one key verified",
			keys:     []string{"admin"},
			cmds:     []string{"go build ./...", "go test ./..."},
			verified: true,
			want: "feat(flags): gate admin behind a feature flag\n\n" +
				"Flags: admin\n" +
				"Verified: go build ./... && go test ./...\n" +
				"Generated-by: flagwire " + Version,
		},
		{
			name:     "several keys verified",
			keys:     []string{"admin", "reports"},
			cmds:     []string{"go build ./...", "go test ./..."},
			verified: true,
			want: "feat(flags): gate admin, reports behind feature flags\n\n" +
				"Flags: admin, reports\n" +
				"Verified: go build ./... && go test ./...\n" +
				"Generated-by: flagwire " + Version,
		},
		{
			name:     "one key not verified",
			keys:     []string{"admin"},
			cmds:     []string{"go build ./..."},
			verified: false,
			want: "feat(flags): gate admin behind a feature flag\n\n" +
				"Flags: admin\n" +
				"Verified: skipped\n" +
				"Generated-by: flagwire " + Version,
		},
	}
	for _, tc := range cases {
		got := commitMessage(tc.keys, tc.cmds, tc.verified)
		if got != tc.want {
			t.Fatalf("%s: got\n%s\nwant\n%s", tc.name, got, tc.want)
		}
	}
}

func TestCommitMessageBodyOmitsFlagsWhenNoKeys(t *testing.T) {
	// provider add commits with no keys: the Flags line is absent, the
	// Verified and Generated-by lines stay (spec 7.6).
	got := commitMessageBody("feat(flags): add the ofrep flag provider",
		nil, []string{"go build ./..."}, true)
	want := "feat(flags): add the ofrep flag provider\n\n" +
		"Verified: go build ./...\n" +
		"Generated-by: flagwire " + Version
	if got != want {
		t.Fatalf("got\n%s\nwant\n%s", got, want)
	}
}

func TestChangedFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "internal", "web"), 0o755); err != nil {
		t.Fatal(err)
	}
	b := newBackup()
	// Changed file (recorded before its contents change).
	if err := b.record(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal(err)
	}
	// Created directory and a file created inside it.
	if err := b.recordDir(filepath.Join(dir, "internal", "web")); err != nil {
		t.Fatal(err)
	}
	if err := b.record(filepath.Join(dir, "internal", "web", "flags.go")); err != nil {
		t.Fatal(err)
	}
	// apply writes a file once it is recorded; one that never appears is
	// left out (TestChangedFilesSkipsMissingCreated).
	if err := os.WriteFile(filepath.Join(dir, "internal", "web", "flags.go"), []byte("package web\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := changedFiles(b, dir)
	sort.Strings(got)
	want := []string{"a.txt", filepath.Join("internal", "web", "flags.go")}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("changedFiles = %v, want %v", got, want)
	}
}

// commitRepo creates a temp git repo on branch main with a.txt, b.txt,
// go.mod and go.sum committed, and a local identity.
func commitRepo(t *testing.T) string {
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
	for name, content := range map[string]string{
		"a.txt":  "a\n",
		"b.txt":  "b\n",
		"go.mod": "module example.com/app\n",
		"go.sum": "",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	must("add", "a.txt", "b.txt", "go.mod", "go.sum")
	must("commit", "-m", "initial")
	return dir
}

func commitFiles(t *testing.T, dir string) []string {
	t.Helper()
	cmd := exec.Command("git", "diff-tree", "--no-commit-id", "--name-only", "-r", "HEAD")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git diff-tree: %v\n%s", err, out)
	}
	var files []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line != "" {
			files = append(files, line)
		}
	}
	sort.Strings(files)
	return files
}

func TestApplyStep8(t *testing.T) {
	dir := commitRepo(t)
	b := newBackup()
	// apply changed a.txt, created internal/web/flags.go, left b.txt alone.
	// go.mod and go.sum are recorded before step 6 changes them.
	for _, name := range []string{"a.txt", "go.mod", "go.sum"} {
		if err := b.record(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "internal", "web"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := b.record(filepath.Join(dir, "internal", "web", "flags.go")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "internal", "web", "flags.go"), []byte("package web\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("dirty\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Step 6's go get / go mod tidy changed go.mod and go.sum before step 8.
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/app\n\nrequire github.com/open-feature/go-sdk v1.0.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.sum"), []byte("github.com/open-feature/go-sdk v1.0.0 h1=fake\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cmds := []string{"go build ./..."}
	line, _, _, err := applyStep8(dir, b, []string{"admin"}, cmds, true, &commitState{})
	if err != nil {
		t.Fatalf("applyStep8: %v", err)
	}
	if line != "committed on branch flagwire/admin" {
		t.Fatalf("line = %q", line)
	}
	if got, _ := gitx.Current(dir); got != "flagwire/admin" {
		t.Fatalf("Current = %q, want flagwire/admin", got)
	}
	got := commitFiles(t, dir)
	want := []string{"a.txt", "go.mod", "go.sum", filepath.Join("internal", "web", "flags.go")}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("commit contains %v, want %v", got, want)
	}
	// b.txt was not staged.
	cmd := exec.Command("git", "status", "--porcelain")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), " M b.txt") {
		t.Fatalf("b.txt staged? status: %q", out)
	}
	// The commit message is 6.5's.
	cmd = exec.Command("git", "log", "-1", "--format=%B")
	cmd.Dir = dir
	msg, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(msg), commitMessage([]string{"admin"}, cmds, true)) {
		t.Fatalf("commit message:\n%s", msg)
	}
}

func TestApplyStep8KeepsCurrentFlagwireBranch(t *testing.T) {
	dir := commitRepo(t)
	cmd := exec.Command("git", "checkout", "-b", "flagwire/admin")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git checkout: %v\n%s", err, out)
	}
	b := newBackup()
	if err := b.record(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	line, _, _, err := applyStep8(dir, b, []string{"reports"}, nil, false, &commitState{})
	if err != nil {
		t.Fatalf("applyStep8: %v", err)
	}
	// The current branch already starts with flagwire/: it is kept as-is.
	if line != "committed on branch flagwire/admin" {
		t.Fatalf("line = %q", line)
	}
	if got, _ := gitx.Current(dir); got != "flagwire/admin" {
		t.Fatalf("Current = %q, want flagwire/admin", got)
	}
	cmd = exec.Command("git", "log", "-1", "--format=%B")
	cmd.Dir = dir
	msg, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(msg), "Verified: skipped") {
		t.Fatalf("commit message:\n%s", msg)
	}
}

// TestChangedFilesSkipsMissingCreated: a file recorded as created that never
// appeared is left out, since git add would fail on it.
func TestChangedFilesSkipsMissingCreated(t *testing.T) {
	dir := t.TempDir()
	b := newBackup()
	if err := b.record(filepath.Join(dir, "never.txt")); err != nil {
		t.Fatal(err)
	}
	if got := changedFiles(b, dir); len(got) != 0 {
		t.Fatalf("changedFiles = %v, want none", got)
	}
}

// TestApplyStep8LeavesUserStaged: with --allow-dirty the user may have
// staged changes of their own; apply's commit holds only apply's files and
// leaves theirs staged (spec 6.5 Commit).
// TestApplyStep8Rollback: a failed commit (a failing pre-commit hook)
// leaves step 8's git changes behind - the files staged, the new branch
// checked out. rollback() undoes all of it: the files are restored and
// unstaged, the starting branch is restored and the created branch
// deleted (spec 6.5).
func TestApplyStep8Rollback(t *testing.T) {
	dir := commitRepo(t)
	hook := filepath.Join(dir, ".git", "hooks", "pre-commit")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\necho 'hook: refusing commit' >&2\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	b := newBackup()
	if err := b.record(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cs := &commitState{}
	_, _, _, err := applyStep8(dir, b, []string{"admin"}, []string{"go build ./..."}, true, cs)
	if err == nil {
		t.Fatal("applyStep8: the failing pre-commit hook should fail the commit")
	}
	if cs.start != "main" || cs.branch != "flagwire/admin" || !cs.onBranch || strings.Join(cs.files, "|") != "a.txt" {
		t.Fatalf("commitState = %+v", cs)
	}
	code, stderr := rollbackCapture(t, dir, b, cs, ExitFail, err)
	if code != ExitFail {
		t.Fatalf("code %d, want %d", code, ExitFail)
	}
	if !strings.Contains(stderr, "hook: refusing commit") {
		t.Fatalf("stderr %q: git's error", stderr)
	}
	// a.txt is restored, and the index is back to HEAD: status is clean.
	if data, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(data) != "a\n" {
		t.Fatalf("a.txt = %q", data)
	}
	cmd := exec.Command("git", "status", "--porcelain")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(out)) != "" {
		t.Fatalf("status not clean: %q", out)
	}
	// Back on the branch we started on; the created branch is gone.
	if got, _ := gitx.Current(dir); got != "main" {
		t.Fatalf("Current = %q, want main", got)
	}
	exists, err := gitx.HasBranch(dir, "flagwire/admin")
	if err != nil {
		t.Fatal(err)
	}
	if exists {
		t.Fatal("flagwire/admin still exists")
	}
}

func TestApplyStep8LeavesUserStaged(t *testing.T) {
	dir := commitRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("the user's\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "add", "b.txt")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git add: %v\n%s", err, out)
	}
	b := newBackup()
	if err := b.record(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("apply's\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := applyStep8(dir, b, []string{"admin"}, nil, false, &commitState{}); err != nil {
		t.Fatalf("applyStep8: %v", err)
	}
	if got := commitFiles(t, dir); strings.Join(got, "|") != "a.txt" {
		t.Fatalf("commit holds %v, want only a.txt", got)
	}
	cmd = exec.Command("git", "status", "--porcelain")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "M  b.txt") {
		t.Fatalf("b.txt should still be staged: %q", out)
	}
}
