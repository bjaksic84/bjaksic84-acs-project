package cli

import (
	"bytes"
	"flag"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// captureProvider runs runProvider with the given args in dir and returns its
// exit code plus what it wrote to stdout and stderr.
func captureProvider(t *testing.T, dir string, args []string) (code int, stdout, stderr string) {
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
	fs := flag.NewFlagSet("provider", flag.ContinueOnError)
	providerFlags(fs)
	fs.Set("dir", dir)
	code = runProvider(fs, args)
	wOut.Close()
	wErr.Close()
	os.Stdout, os.Stderr = oldOut, oldErr
	var bOut, bErr bytes.Buffer
	_, _ = io.Copy(&bOut, rOut)
	_, _ = io.Copy(&bErr, rErr)
	return code, bOut.String(), bErr.String()
}

func TestRunProviderUsage(t *testing.T) {
	mod := t.TempDir()
	if err := os.WriteFile(filepath.Join(mod, "go.mod"),
		[]byte("module example.com/x\n\ngo 1.27.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		args    []string
		wantErr string // substring of stderr
	}{
		{name: "no subcommand", args: nil, wantErr: "provider needs a subcommand"},
		{name: "add without a name", args: []string{"add"}, wantErr: `provider add takes only "ofrep"`},
		{name: "add with another name", args: []string{"add", "launchdarkly"}, wantErr: `provider add takes only "ofrep"`},
		{name: "list with an argument", args: []string{"list", "ofrep"}, wantErr: "provider list takes no arguments"},
		{name: "unknown subcommand", args: []string{"remove"}, wantErr: `unknown provider subcommand "remove"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _, errOut := captureProvider(t, mod, tc.args)
			if code != ExitUsage {
				t.Fatalf("exit code = %d, want %d (stderr %q)", code, ExitUsage, errOut)
			}
			if !strings.Contains(errOut, tc.wantErr) {
				t.Errorf("stderr = %q, want it to contain %q", errOut, tc.wantErr)
			}
		})
	}
}

func TestRunProviderList(t *testing.T) {
	t.Run("prints one line per provider", func(t *testing.T) {
		mod := t.TempDir()
		if err := os.WriteFile(filepath.Join(mod, "go.mod"),
			[]byte("module example.com/x\n\ngo 1.27.0\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(mod, "flagwire.toml"),
			[]byte("module = \"example.com/x\"\n\nproviders = [\"env\", \"ofrep\"]\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out, errOut := captureProvider(t, mod, []string{"list"})
		if code != ExitOK {
			t.Fatalf("exit code = %d, want %d (stderr %q)", code, ExitOK, errOut)
		}
		if out != "env\nofrep\n" {
			t.Fatalf("stdout = %q, want %q", out, "env\nofrep\n")
		}
	})
	t.Run("no flagwire.toml prints env", func(t *testing.T) {
		mod := t.TempDir()
		if err := os.WriteFile(filepath.Join(mod, "go.mod"),
			[]byte("module example.com/x\n\ngo 1.27.0\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out, errOut := captureProvider(t, mod, []string{"list"})
		if code != ExitOK {
			t.Fatalf("exit code = %d, want %d (stderr %q)", code, ExitOK, errOut)
		}
		if out != "env\n" {
			t.Fatalf("stdout = %q, want %q", out, "env\n")
		}
	})
	t.Run("no providers key prints env", func(t *testing.T) {
		mod := t.TempDir()
		if err := os.WriteFile(filepath.Join(mod, "go.mod"),
			[]byte("module example.com/x\n\ngo 1.27.0\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(mod, "flagwire.toml"),
			[]byte("module = \"example.com/x\"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out, errOut := captureProvider(t, mod, []string{"list"})
		if code != ExitOK {
			t.Fatalf("exit code = %d, want %d (stderr %q)", code, ExitOK, errOut)
		}
		if out != "env\n" {
			t.Fatalf("stdout = %q, want %q", out, "env\n")
		}
	})
	t.Run("empty providers array prints env", func(t *testing.T) {
		mod := t.TempDir()
		if err := os.WriteFile(filepath.Join(mod, "go.mod"),
			[]byte("module example.com/x\n\ngo 1.27.0\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(mod, "flagwire.toml"),
			[]byte("module = \"example.com/x\"\nproviders = []\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out, errOut := captureProvider(t, mod, []string{"list"})
		if code != ExitOK {
			t.Fatalf("exit code = %d, want %d (stderr %q)", code, ExitOK, errOut)
		}
		if out != "env\n" {
			t.Fatalf("stdout = %q, want %q", out, "env\n")
		}
	})
}

func TestRunProviderAddAlreadyEnabled(t *testing.T) {
	// ofrep is already a provider: nothing changes, no git check, exit 0.
	mod := t.TempDir()
	if err := os.WriteFile(filepath.Join(mod, "go.mod"),
		[]byte("module example.com/x\n\ngo 1.27.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mod, "flagwire.toml"),
		[]byte("module = \"example.com/x\"\n\nproviders = [\"env\", \"ofrep\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := captureProvider(t, mod, []string{"add", "ofrep"})
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d (stdout %q, stderr %q)", code, ExitOK, out, errOut)
	}
	if out != "provider ofrep is already enabled\n" {
		t.Fatalf("stdout = %q, want %q", out, "provider ofrep is already enabled\n")
	}
}
