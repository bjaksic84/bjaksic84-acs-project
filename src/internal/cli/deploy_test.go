package cli

import (
	"bytes"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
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
	fs.SetOutput(io.Discard) // errors are reported as `flagwire: <message>`
	deployFlags(fs)
	fs.Set("dir", dir)
	pos, err := splitFlags(fs, args)
	if err != nil {
		t.Fatal(err)
	}
	code = runDeploy(fs, pos)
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

// TestDeployComposeLines checks the compose snippet's comment, image,
// volume and app lines written out as text (spec 7.8). TestRunDeploy
// compares against flagd.ComposeSnippet, the function it tests, so a
// `./` before an absolute path would pass there; the absolute file's
// volume line must not get one.
func TestDeployComposeLines(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "flagd_file",
			args: []string{"snippet", "compose"},
			want: []string{
				"# flagd serves the flags in ops/f.json over OFREP.",
				"    image: ghcr.io/open-feature/flagd:v0.18.2",
				"      - ./ops/f.json:/etc/flagd/flags.flagd.json:ro",
				"  app:",
			},
		},
		{
			name: "absolute file with app and image",
			args: []string{"snippet", "compose", "--file", "/abs/f.json", "--app", "web", "--image", "img:1"},
			want: []string{
				"# flagd serves the flags in /abs/f.json over OFREP.",
				"    image: img:1",
				"      - /abs/f.json:/etc/flagd/flags.flagd.json:ro",
				"  web:",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mod := writeDeployModule(t, true)
			code, out, errOut := captureDeploy(t, mod, tc.args)
			if code != ExitOK {
				t.Fatalf("exit code = %d, want %d (stdout %q, stderr %q)", code, ExitOK, out, errOut)
			}
			for _, line := range tc.want {
				if !strings.Contains(out, line+"\n") {
					t.Errorf("stdout lacks line %q:\n%s", line, out)
				}
			}
		})
	}
}
