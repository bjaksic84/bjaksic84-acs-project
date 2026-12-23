package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestFlagdPath checks flagdPath resolves a relative file under the module
// and leaves an absolute one as it is (spec 7.7).
func TestFlagdPath(t *testing.T) {
	cases := []struct {
		name string
		dir  string
		file string
		want string
	}{
		{name: "relative", dir: "/mod", file: "ops/f.json", want: "/mod/ops/f.json"},
		{name: "absolute", dir: "/mod", file: "/tmp/x.json", want: "/tmp/x.json"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := flagdPath(tc.dir, tc.file); got != tc.want {
				t.Errorf("flagdPath(%q, %q) = %q, want %q", tc.dir, tc.file, got, tc.want)
			}
		})
	}
}

// TestAbsoluteFlagdFile checks a flagd_file set to an absolute path in
// flagwire.toml is used as it is, not joined under the module (spec 7.7):
// the file lives in a second temp dir, and sync, toggle, status and deploy
// all reach it.
func TestAbsoluteFlagdFile(t *testing.T) {
	mod := t.TempDir()
	other := t.TempDir()
	file := filepath.Join(other, "flags.flagd.json")
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(mod, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/x\n\ngo 1.27.0\n")
	write("flagwire.toml", fmt.Sprintf("module = \"example.com/x\"\nflagd_file = %q\n", file))
	write("flags.json", `{"flags": {"admin": {"defaultValue": true, "flagType": "boolean"}}}`)

	// sync flagd writes the file at the absolute path.
	code, out, errOut := captureSync(t, mod, []string{"flagd"})
	if code != ExitOK {
		t.Fatalf("sync: exit code = %d, want %d (stdout %q, stderr %q)", code, ExitOK, out, errOut)
	}
	if out != "added admin (on)\nwrote "+file+"\n" {
		t.Fatalf("sync: stdout = %q, want the added line and wrote %q", out, file)
	}
	if errOut != "" {
		t.Fatalf("sync: stderr = %q, want none", errOut)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("read the flagd file: %v", err)
	}
	if !strings.Contains(string(data), `"defaultVariant": "on"`) {
		t.Fatalf("sync: flagd file = %s, want defaultVariant on", data)
	}

	// toggle rewrites the file in place and names it as given.
	code, out, errOut = captureToggle(t, mod, []string{"admin", "off"})
	if code != ExitOK {
		t.Fatalf("toggle: exit code = %d, want %d (stdout %q, stderr %q)", code, ExitOK, out, errOut)
	}
	if out != "admin: off in "+file+"\n" {
		t.Fatalf("toggle: stdout = %q, want the toggle line naming %q", out, file)
	}
	data, err = os.ReadFile(file)
	if err != nil {
		t.Fatalf("read the flagd file: %v", err)
	}
	if !strings.Contains(string(data), `"defaultVariant": "off"`) {
		t.Fatalf("toggle: flagd file = %s, want defaultVariant off", data)
	}

	// status reads the same file.
	variants, ok, err := loadFlagdVariants(mod, file)
	if err != nil || !ok {
		t.Fatalf("loadFlagdVariants: ok = %v, err = %v", ok, err)
	}
	if variants["admin"] != "off" {
		t.Fatalf("loadFlagdVariants: admin = %q, want off", variants["admin"])
	}

	// deploy snippet k8s embeds the file's content.
	code, out, errOut = captureDeploy(t, mod, []string{"snippet", "k8s"})
	if code != ExitOK {
		t.Fatalf("deploy: exit code = %d, want %d (stdout %q, stderr %q)", code, ExitOK, out, errOut)
	}
	if !strings.Contains(out, `"defaultVariant": "off"`) {
		t.Fatalf("deploy: stdout lacks the flagd content:\n%s", out)
	}
}
