package cli

import (
	"bytes"
	"flag"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/flagd"
)

// captureDeploy runs runDeploy with the given args in dir and returns its
// exit code plus what it wrote to stdout and stderr.
func captureDeploy(t *testing.T, dir string, args []string) (code int, stdout, stderr string) {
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
	fs := flag.NewFlagSet("deploy", flag.ContinueOnError)
	deployFlags(fs)
	fs.Set("dir", dir)
	code = runDeploy(fs, args)
	wOut.Close()
	wErr.Close()
	os.Stdout, os.Stderr = oldOut, oldErr
	var bOut, bErr bytes.Buffer
	_, _ = io.Copy(&bOut, rOut)
	_, _ = io.Copy(&bErr, rErr)
	return code, bOut.String(), bErr.String()
}

// writeDeployModule returns a fresh module whose flagwire.toml sets
// flagd_file to ops/f.json. When withFile is true it also writes a flagd
// file there (oneFlagdFile).
func writeDeployModule(t *testing.T, withFile bool) string {
	t.Helper()
	mod := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		full := filepath.Join(mod, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/x\n\ngo 1.27.0\n")
	write("flagwire.toml", "module = \"example.com/x\"\nflagd_file = \"ops/f.json\"\n")
	if withFile {
		write("ops/f.json", oneFlagdFile)
	}
	return mod
}

func TestRunDeploy(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		withFile bool
		wantCode int
		wantOut  string
	}{
		{
			name:     "compose with flagd_file",
			args:     []string{"snippet", "compose"},
			withFile: true,
			wantCode: ExitOK,
			wantOut:  flagd.ComposeSnippet("app", flagd.DefaultFlagdImage, "ops/f.json"),
		},
		{
			name:     "compose with a relative --file",
			args:     []string{"snippet", "compose", "--file", "deploy/flags.json"},
			withFile: true,
			wantCode: ExitOK,
			wantOut:  flagd.ComposeSnippet("app", flagd.DefaultFlagdImage, "deploy/flags.json"),
		},
		{
			name:     "compose with an absolute --file",
			args:     []string{"snippet", "compose", "--file", "/abs/flags.flagd.json"},
			withFile: true,
			wantCode: ExitOK,
			wantOut:  flagd.ComposeSnippet("app", flagd.DefaultFlagdImage, "/abs/flags.flagd.json"),
		},
		{
			name:     "k8s embeds the flagd file's content",
			args:     []string{"snippet", "k8s"},
			withFile: true,
			wantCode: ExitOK,
			wantOut:  flagd.K8sSnippet("app", flagd.DefaultFlagdImage, []byte(oneFlagdFile)),
		},
		{
			name:     "k8s with a missing file",
			args:     []string{"snippet", "k8s"},
			withFile: false,
			wantCode: ExitFail,
			wantOut:  "",
		},
		{
			name:     "no kind",
			args:     []string{"snippet"},
			wantCode: ExitUsage,
			wantOut:  "",
		},
		{
			name:     "unknown kind",
			args:     []string{"snippet", "docker"},
			wantCode: ExitUsage,
			wantOut:  "",
		},
		{
			name:     "extra argument",
			args:     []string{"snippet", "compose", "extra"},
			wantCode: ExitUsage,
			wantOut:  "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mod := writeDeployModule(t, tc.withFile)
			code, out, errOut := captureDeploy(t, mod, tc.args)
			if code != tc.wantCode {
				t.Fatalf("exit code = %d, want %d (stdout %q, stderr %q)", code, tc.wantCode, out, errOut)
			}
			if out != tc.wantOut {
				t.Errorf("stdout = %q, want %q", out, tc.wantOut)
			}
			if tc.wantCode == ExitOK && errOut != "" {
				t.Errorf("stderr = %q, want none", errOut)
			}
		})
	}
}
