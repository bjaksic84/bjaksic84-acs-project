package cli

import (
	"bytes"
	"flag"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// capturePR runs runPR with the given args in dir and returns its exit code
// plus what it wrote to stdout and stderr.
func capturePR(t *testing.T, dir string, args []string) (code int, stdout, stderr string) {
	t.Helper()
	oldOut, oldErr := os.Stdout, os.Stderr
	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	rErr, wErr, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout, os.Stderr = wOut, wErr
	fs := flag.NewFlagSet("pr", flag.ContinueOnError)
	fs.SetOutput(io.Discard) // errors are reported as `flagwire: <message>`
	prFlags(fs)
	fs.Set("dir", dir)
	if err := fs.Parse(args); err != nil {
		t.Fatal(err)
	}
	code = runPR(fs, fs.Args())
	wOut.Close()
	wErr.Close()
	os.Stdout, os.Stderr = oldOut, oldErr
	var bOut, bErr bytes.Buffer
	_, _ = io.Copy(&bOut, rOut)
	_, _ = io.Copy(&bErr, rErr)
	return code, bOut.String(), bErr.String()
}

// git runs a git command in dir, failing the test on error.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// TestRunPRRefuses checks the preconditions of spec 7.5: each refusal prints
// its exact line and exits 1 before any remote or request is touched.
func TestRunPRRefuses(t *testing.T) {
	dir := commitRepo(t)

	t.Run("no token", func(t *testing.T) {
		t.Setenv("FLAGWIRE_GITHUB_TOKEN", "")
		code, out, errOut := capturePR(t, dir, nil)
		if code != ExitFail {
			t.Fatalf("exit code = %d, want %d (stdout %q, stderr %q)", code, ExitFail, out, errOut)
		}
		want := "flagwire: not logged in to github; run flagwire auth login github\n"
		if errOut != want {
			t.Fatalf("stderr = %q, want %q", errOut, want)
		}
	})

	t.Run("not on a flagwire branch", func(t *testing.T) {
		t.Setenv("FLAGWIRE_GITHUB_TOKEN", "ghp_test")
		code, out, errOut := capturePR(t, dir, nil)
		if code != ExitFail {
			t.Fatalf("exit code = %d, want %d (stdout %q, stderr %q)", code, ExitFail, out, errOut)
		}
		want := "flagwire: not on a flagwire branch\n"
		if errOut != want {
			t.Fatalf("stderr = %q, want %q", errOut, want)
		}
	})

	t.Run("dirty tree", func(t *testing.T) {
		t.Setenv("FLAGWIRE_GITHUB_TOKEN", "ghp_test")
		git(t, dir, "checkout", "-b", "flagwire/admin")
		if err := os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out, errOut := capturePR(t, dir, nil)
		if code != ExitFail {
			t.Fatalf("exit code = %d, want %d (stdout %q, stderr %q)", code, ExitFail, out, errOut)
		}
		want := "flagwire: working tree has uncommitted changes; commit or stash them\n"
		if errOut != want {
			t.Fatalf("stderr = %q, want %q", errOut, want)
		}
	})
}
