package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestEarlyFailureRollsBack checks spec 6.5's "a failure in steps 2 to 5":
// a failure between the manifest step and the go.mod/go.sum record rolls
// every changed file back, exits 1, and leaves the working tree clean.
// The file named internal/flags blocks the flags package apply would
// generate, so both commands fail there, after the manifest is changed.
func TestEarlyFailureRollsBack(t *testing.T) {
	for _, args := range [][]string{
		{"apply", "--key", "admin", "--candidate", "route:GET /admin/orders"},
		{"adopt", "FEATURE_RECOMMENDATIONS"},
	} {
		t.Run(args[0], func(t *testing.T) {
			dir := shopCopy(t, []string{"init"})
			must := func(args ...string) {
				t.Helper()
				cmd := exec.Command("git", args...)
				cmd.Dir = dir
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("git %v: %v\n%s", args, err, out)
				}
			}
			// The identity, as in commitRepo (CI has none).
			must("init", "-b", "main")
			must("config", "user.name", "flagwire test")
			must("config", "user.email", "test@example.com")
			if err := os.MkdirAll(filepath.Join(dir, "internal"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "internal", "flags"), []byte("x\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			must("add", "-A")
			must("commit", "-m", "initial")

			args = append([]string{args[0], "--dir", dir}, args[1:]...)
			code, out, errOut := capture(t, args)
			if code != ExitFail {
				t.Fatalf("code = %d, want %d; stdout %q, stderr %q", code, ExitFail, out, errOut)
			}
			cmd := exec.Command("git", "status", "--porcelain")
			cmd.Dir = dir
			status, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("git status: %v\n%s", err, status)
			}
			if string(status) != "" {
				t.Fatalf("working tree not clean:\n%s", status)
			}
		})
	}
}
