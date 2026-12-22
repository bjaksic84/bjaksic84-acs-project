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

// captureToggle runs runToggle with the given args in dir and returns its
// exit code plus what it wrote to stdout and stderr.
func captureToggle(t *testing.T, dir string, args []string) (code int, stdout, stderr string) {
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
	fs := flag.NewFlagSet("toggle", flag.ContinueOnError)
	toggleFlags(fs)
	fs.Set("dir", dir)
	code = runToggle(fs, args)
	wOut.Close()
	wErr.Close()
	os.Stdout, os.Stderr = oldOut, oldErr
	var bOut, bErr bytes.Buffer
	_, _ = io.Copy(&bOut, rOut)
	_, _ = io.Copy(&bErr, rErr)
	return code, bOut.String(), bErr.String()
}

func writeToggleModule(t *testing.T, mod, flagdFile string) {
	t.Helper()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(mod, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/x\n\ngo 1.27.0\n")
	write("flagwire.toml", "module = \"example.com/x\"\n")
	write("flags.flagd.json", flagdFile)
}

// oneFlagdFile is a flagd file with one boolean flag set to on.
const oneFlagdFile = `{
  "$schema": "https://flagd.dev/schema/v0/flags.json",
  "flags": {
    "admin": {
      "defaultVariant": "on",
      "state": "ENABLED",
      "variants": {
        "off": false,
        "on": true
      }
    }
  }
}
`

func TestRunToggleUsage(t *testing.T) {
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
		{name: "no args", args: nil, wantErr: "toggle takes a flag key and a value"},
		{name: "one arg", args: []string{"admin"}, wantErr: "toggle takes a flag key and a value"},
		{name: "three args", args: []string{"admin", "on", "extra"}, wantErr: "toggle takes a flag key and a value"},
		{name: "bad value", args: []string{"admin", "maybe"}, wantErr: "the value must be on or off"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _, errOut := captureToggle(t, mod, tc.args)
			if code != ExitUsage {
				t.Fatalf("exit code = %d, want %d (stderr %q)", code, ExitUsage, errOut)
			}
			if !strings.Contains(errOut, tc.wantErr) {
				t.Errorf("stderr = %q, want it to contain %q", errOut, tc.wantErr)
			}
		})
	}
}

func TestRunToggle(t *testing.T) {
	mod := t.TempDir()
	writeToggleModule(t, mod, oneFlagdFile)
	// A hard link must see the change: the file is rewritten in place.
	hard := filepath.Join(mod, "hard.json")
	if err := os.Link(filepath.Join(mod, "flags.flagd.json"), hard); err != nil {
		t.Fatal(err)
	}

	code, out, errOut := captureToggle(t, mod, []string{"admin", "off"})
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d (stdout %q, stderr %q)", code, ExitOK, out, errOut)
	}
	if out != "admin: off in flags.flagd.json\n" {
		t.Fatalf("stdout = %q, want the toggle line", out)
	}
	if errOut != "" {
		t.Fatalf("stderr = %q, want none", errOut)
	}
	data, err := os.ReadFile(hard)
	if err != nil {
		t.Fatalf("read the hard link: %v", err)
	}
	if !strings.Contains(string(data), `"defaultVariant": "off"`) {
		t.Fatalf("hard link does not show the new defaultVariant: %s", data)
	}
	if strings.Contains(string(data), `"defaultVariant": "on"`) {
		t.Fatalf("hard link still shows the old defaultVariant: %s", data)
	}
}

func TestRunToggleErrors(t *testing.T) {
	mod := t.TempDir()
	writeToggleModule(t, mod, oneFlagdFile)

	t.Run("unknown key", func(t *testing.T) {
		code, _, errOut := captureToggle(t, mod, []string{"nosuch", "on"})
		if code != ExitFail {
			t.Fatalf("exit code = %d, want %d (stderr %q)", code, ExitFail, errOut)
		}
		want := `flagwire: flag "nosuch" is not in flags.flagd.json; run flagwire sync flagd`
		if errOut != want+"\n" {
			t.Fatalf("stderr = %q, want %q", errOut, want)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		if err := os.Remove(filepath.Join(mod, "flags.flagd.json")); err != nil {
			t.Fatal(err)
		}
		code, _, errOut := captureToggle(t, mod, []string{"admin", "on"})
		if code != ExitFail {
			t.Fatalf("exit code = %d, want %d (stderr %q)", code, ExitFail, errOut)
		}
		want := `flagwire: flags.flagd.json does not exist; run flagwire sync flagd`
		if errOut != want+"\n" {
			t.Fatalf("stderr = %q, want %q", errOut, want)
		}
	})

	t.Run("not a flagd file", func(t *testing.T) {
		if err := os.WriteFile(filepath.Join(mod, "flags.flagd.json"), []byte("null"), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out, errOut := captureToggle(t, mod, []string{"admin", "on"})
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
	})
}

func TestK8sArgs(t *testing.T) {
	cases := []struct {
		ctx, ns string
		rest    []string
		want    []string
	}{
		{ctx: "", ns: "default", rest: []string{"apply", "-f", "-"},
			want: []string{"--namespace", "default", "apply", "-f", "-"}},
		{ctx: "k3d-glas", ns: "glas",
			rest: []string{"create", "configmap", "glas-flags",
				"--from-file=flags.flagd.json=/x/flags.flagd.json", "--dry-run=client", "-o", "yaml"},
			want: []string{"--context", "k3d-glas", "--namespace", "glas", "create", "configmap",
				"glas-flags", "--from-file=flags.flagd.json=/x/flags.flagd.json", "--dry-run=client", "-o", "yaml"}},
	}
	for _, tc := range cases {
		got := k8sArgs(tc.ctx, tc.ns, tc.rest...)
		if strings.Join(got, " ") != strings.Join(tc.want, " ") {
			t.Errorf("k8sArgs(%q, %q, %v) = %v, want %v", tc.ctx, tc.ns, tc.rest, got, tc.want)
		}
	}
}

func TestApplyConfigMapNoKubectl(t *testing.T) {
	mod := t.TempDir()
	writeToggleModule(t, mod, oneFlagdFile)
	// With no kubectl on PATH the toggle's ConfigMap step fails with an
	// error that names kubectl.
	t.Setenv("PATH", mod)
	err := applyConfigMap("glas-flags", "glas", "", filepath.Join(mod, "flags.flagd.json"))
	if err == nil {
		t.Fatal("want an error when kubectl is missing")
	}
	if !strings.Contains(err.Error(), "kubectl") {
		t.Fatalf("error = %q, want it to name kubectl", err)
	}
}
