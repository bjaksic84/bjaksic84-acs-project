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

// captureSync runs runSync with the given args in dir and returns its exit
// code plus what it wrote to stdout and stderr.
func captureSync(t *testing.T, dir string, args []string) (code int, stdout, stderr string) {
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
	fs := flag.NewFlagSet("sync", flag.ContinueOnError)
	syncFlags(fs)
	fs.Set("dir", dir)
	code = runSync(fs, args)
	wOut.Close()
	wErr.Close()
	os.Stdout, os.Stderr = oldOut, oldErr
	var bOut, bErr bytes.Buffer
	_, _ = io.Copy(&bOut, rOut)
	_, _ = io.Copy(&bErr, rErr)
	return code, bOut.String(), bErr.String()
}

func TestRunSyncUsage(t *testing.T) {
	mod := t.TempDir()
	if err := os.WriteFile(filepath.Join(mod, "go.mod"),
		[]byte("module example.com/x\n\ngo 1.27.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{name: "no subcommand", args: nil, wantErr: `sync takes only the "flagd" subcommand`},
		{name: "unknown subcommand", args: []string{"ofrep"}, wantErr: `sync takes only the "flagd" subcommand`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _, errOut := captureSync(t, mod, tc.args)
			if code != ExitUsage {
				t.Fatalf("exit code = %d, want %d (stderr %q)", code, ExitUsage, errOut)
			}
			if !strings.Contains(errOut, tc.wantErr) {
				t.Errorf("stderr = %q, want it to contain %q", errOut, tc.wantErr)
			}
		})
	}
}

func TestRunSyncFlagd(t *testing.T) {
	mod := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(mod, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/x\n\ngo 1.27.0\n")
	write("flagwire.toml", "module = \"example.com/x\"\n")
	write("flags.json", `{
  "flags": {
    "admin": {"defaultValue": true, "description": "admin", "flagType": "boolean"},
    "banner-text": {"defaultValue": "hello", "description": "text", "flagType": "string"},
    "recommendations": {"defaultValue": false, "description": "recs", "flagType": "boolean"}
  }
}`)

	code, out, errOut := captureSync(t, mod, []string{"flagd"})
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d (stdout %q, stderr %q)", code, ExitOK, out, errOut)
	}
	if out != "added admin (on)\nadded recommendations (off)\nwrote flags.flagd.json\n" {
		t.Fatalf("stdout = %q, want the three report lines and wrote", out)
	}
	if errOut != "flagwire: warning: banner-text is not a boolean flag; skipped\n" {
		t.Fatalf("stderr = %q, want the banner-text warning", errOut)
	}
	want := `{
  "$schema": "https://flagd.dev/schema/v0/flags.json",
  "flags": {
    "admin": {
      "defaultVariant": "on",
      "state": "ENABLED",
      "variants": {
        "off": false,
        "on": true
      }
    },
    "recommendations": {
      "defaultVariant": "off",
      "state": "ENABLED",
      "variants": {
        "off": false,
        "on": true
      }
    }
  }
}
`
	got, err := os.ReadFile(filepath.Join(mod, "flags.flagd.json"))
	if err != nil {
		t.Fatalf("read the flagd file: %v", err)
	}
	if string(got) != want {
		t.Fatalf("flagd file = %s, want %s", got, want)
	}
}

func TestRunSyncFlagdBadFile(t *testing.T) {
	mod := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(mod, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/x\n\ngo 1.27.0\n")
	write("flagwire.toml", "module = \"example.com/x\"\n")
	write("flags.json", `{"flags": {"admin": {"defaultValue": true, "flagType": "boolean"}}}`)
	write("flags.flagd.json", "null")

	code, out, errOut := captureSync(t, mod, []string{"flagd"})
	if code != ExitFail {
		t.Fatalf("exit code = %d, want %d (stdout %q, stderr %q)", code, ExitFail, out, errOut)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want none", out)
	}
	want := `flagwire: flags.flagd.json: not a JSON object: not a flagd file`
	if errOut != want+"\n" {
		t.Fatalf("stderr = %q, want %q", errOut, want)
	}
	// The failure happens before any change.
	data, err := os.ReadFile(filepath.Join(mod, "flags.flagd.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "null" {
		t.Fatalf("flagd file changed: %s", data)
	}
}
