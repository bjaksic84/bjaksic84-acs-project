package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

// TestScanPlainJobs: plain scan of the worker fixture lists a job candidate
// per go statement, as "  job  <target>  <file>:<line>" (spec 7.1).
func TestScanPlainJobs(t *testing.T) {
	dir := filepath.Join(repoRoot, "tests", "fixtures", "worker")
	code, out, errOut := capture(t, []string{"scan", "--dir", dir})
	if code != ExitOK {
		t.Fatalf("scan: exit code = %d, want %d (stdout %q, stderr %q)", code, ExitOK, out, errOut)
	}
	if !strings.Contains(out, "  job  jobs.Worker.Cleanup  cmd/worker/main.go:17\n") {
		t.Errorf("stdout does not contain the Cleanup job row:\n%s", out)
	}
}
