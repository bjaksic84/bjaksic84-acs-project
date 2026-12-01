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

const wantTOML = `# flagwire configuration. Edit freely; flagwire init --force rewrites it.
module = "example.com/shop"
flags_package = "internal/flags"
manifest = "flags.json"
providers = ["env"]
env_prefix = "FLAG_"
flagd_file = "flags.flagd.json"

[verify]
commands = ["go build ./...", "go vet ./...", "go test ./..."]

# [llm]
# base_url = "http://127.0.0.1:1234/v1"
# model = "qwen3.8-27b-gsq-rco"
`

func TestRenderTOML(t *testing.T) {
	if got := renderTOML("example.com/shop", "internal/flags"); got != wantTOML {
		t.Fatalf("renderTOML mismatch:\n--- got\n%s--- want\n%s", got, wantTOML)
	}
}

func TestModuleFromGoMod(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    string
		err     bool
	}{
		{"plain", "module example.com/shop\n\ngo 1.24\n", "example.com/shop", false},
		{"quoted", `module "example.com/quoted"`, "example.com/quoted", false},
		{"tab separated", "module\texample.com/tabbed\n", "example.com/tabbed", false},
		{"no module line", "go 1.24\n", "", true},
		{"empty value", "module \n", "", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "go.mod")
			if err := os.WriteFile(path, []byte(tc.content), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := moduleFromGoMod(path)
			if tc.err && err == nil {
				t.Fatalf("expected error, got %q", got)
			}
			if !tc.err && (err != nil || got != tc.want) {
				t.Fatalf("got (%q, %v), want (%q, nil)", got, err, tc.want)
			}
		})
	}
	t.Run("missing file", func(t *testing.T) {
		if _, err := moduleFromGoMod(filepath.Join(t.TempDir(), "go.mod")); err == nil {
			t.Fatal("expected error for missing go.mod")
		}
	})
}

func TestValidateManifest(t *testing.T) {
	cases := []struct {
		name    string
		content string
		err     bool
	}{
		{"empty flags", `{"$schema": "x", "flags": {}}`, false},
		{"with flags", `{"flags": {"a": {"flagType": "boolean"}}}`, false},
		{"not json", `{nope`, true},
		{"top-level array", `[1, 2]`, true},
		{"missing flags", `{"$schema": "x"}`, true},
		{"flags is array", `{"flags": [1, 2]}`, true},
		{"flags is string", `{"flags": "nope"}`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if gotErr := validateManifest([]byte(tc.content)) != ""; gotErr != tc.err {
				t.Fatalf("validateManifest(%q): error = %v, want %v", tc.content, gotErr, tc.err)
			}
		})
	}
}

func TestEmptyManifest(t *testing.T) {
	data, err := emptyManifest()
	if err != nil {
		t.Fatal(err)
	}
	want := "{\n  \"$schema\": \"https://raw.githubusercontent.com/open-feature/cli/refs/heads/main/schema/v0/flag-manifest.json\",\n  \"flags\": {}\n}\n"
	if string(data) != want {
		t.Fatalf("got %q, want %q", data, want)
	}
}

func TestAddGitignoreLine(t *testing.T) {
	check := func(t *testing.T, dir, want string, wantAdded bool) {
		t.Helper()
		added, err := addGitignoreLine(dir)
		if err != nil || added != wantAdded {
			t.Fatalf("added = %v (want %v), err = %v", added, wantAdded, err)
		}
		data, _ := os.ReadFile(filepath.Join(dir, ".gitignore"))
		if string(data) != want {
			t.Fatalf(".gitignore = %q, want %q", data, want)
		}
	}

	t.Run("creates file", func(t *testing.T) {
		check(t, t.TempDir(), ".flagwire/\n", true)
	})
	t.Run("appends to existing", func(t *testing.T) {
		dir := t.TempDir()
		mustWrite(t, filepath.Join(dir, ".gitignore"), "bin/\n")
		check(t, dir, "bin/\n.flagwire/\n", true)
	})
	t.Run("existing file without trailing newline", func(t *testing.T) {
		dir := t.TempDir()
		mustWrite(t, filepath.Join(dir, ".gitignore"), "bin/")
		check(t, dir, "bin/\n.flagwire/\n", true)
	})
	t.Run("already present leaves file alone", func(t *testing.T) {
		dir := t.TempDir()
		mustWrite(t, filepath.Join(dir, ".gitignore"), "bin/\n.flagwire/\n")
		check(t, dir, "bin/\n.flagwire/\n", false)
	})
	t.Run("empty file", func(t *testing.T) {
		dir := t.TempDir()
		mustWrite(t, filepath.Join(dir, ".gitignore"), "")
		check(t, dir, ".flagwire/\n", true)
	})
}

func TestRunInit(t *testing.T) {
	t.Run("fresh module writes all three files", func(t *testing.T) {
		dir := t.TempDir()
		mustWrite(t, filepath.Join(dir, "go.mod"), "module example.com/shop\n\ngo 1.24\n")
		if err := os.MkdirAll(filepath.Join(dir, "internal"), 0o755); err != nil {
			t.Fatal(err)
		}

		out, errOut, code := runInitCaptured(t, dir)
		if code != ExitOK {
			t.Fatalf("exit %d: stderr %q", code, errOut)
		}
		want := "initialised flagwire in " + dir + "\n  wrote flagwire.toml\n  wrote flags.json\n  wrote .gitignore\n"
		if out != want {
			t.Fatalf("stdout = %q, want %q", out, want)
		}
		mustEqual(t, filepath.Join(dir, "flagwire.toml"), wantTOML)
		data, _ := os.ReadFile(filepath.Join(dir, "flags.json"))
		if _, err := emptyManifest(); err != nil {
			t.Fatal(err)
		}
		wantManifest := "{\n  \"$schema\": \"https://raw.githubusercontent.com/open-feature/cli/refs/heads/main/schema/v0/flag-manifest.json\",\n  \"flags\": {}\n}\n"
		if string(data) != wantManifest {
			t.Fatalf("flags.json = %q", data)
		}
		mustEqual(t, filepath.Join(dir, ".gitignore"), ".flagwire/\n")
	})

	t.Run("keeps a valid existing manifest as it is", func(t *testing.T) {
		dir := t.TempDir()
		mustWrite(t, filepath.Join(dir, "go.mod"), "module example.com/shop\n\ngo 1.24\n")
		kept := `{"flags": {"dark-mode": {"defaultValue": false}}}`
		mustWrite(t, filepath.Join(dir, "flags.json"), kept)

		out, _, code := runInitCaptured(t, dir)
		if code != ExitOK {
			t.Fatalf("exit %d", code)
		}
		if strings.Contains(out, "wrote flags.json") {
			t.Fatalf("stdout mentions flags.json: %q", out)
		}
		mustEqual(t, filepath.Join(dir, "flags.json"), kept)
	})

	t.Run("refuses an invalid manifest before writing anything", func(t *testing.T) {
		dir := t.TempDir()
		mustWrite(t, filepath.Join(dir, "go.mod"), "module example.com/shop\n\ngo 1.24\n")
		bad := `{"flags": [1, 2]}`
		mustWrite(t, filepath.Join(dir, "flags.json"), bad)

		out, errOut, code := runInitCaptured(t, dir)
		if code != ExitFail {
			t.Fatalf("exit %d", code)
		}
		if !strings.Contains(errOut, "flagwire: flags.json is not a valid manifest") {
			t.Fatalf("stderr = %q", errOut)
		}
		if out != "" {
			t.Fatalf("stdout should be empty, got %q", out)
		}
		for _, name := range []string{"flagwire.toml", ".gitignore"} {
			if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
				t.Fatalf("%s was written", name)
			}
		}
		mustEqual(t, filepath.Join(dir, "flags.json"), bad)
	})

	t.Run("refuses when flagwire.toml exists without --force", func(t *testing.T) {
		dir := t.TempDir()
		mustWrite(t, filepath.Join(dir, "go.mod"), "module example.com/shop\n\ngo 1.24\n")
		mustWrite(t, filepath.Join(dir, "flagwire.toml"), "# old\n")

		out, errOut, code := runInitCaptured(t, dir)
		if code != ExitFail {
			t.Fatalf("exit %d", code)
		}
		wantErr := "flagwire: already initialised (flagwire.toml exists); use --force to rewrite it\n"
		if errOut != wantErr {
			t.Fatalf("stderr = %q, want %q", errOut, wantErr)
		}
		if out != "" {
			t.Fatalf("stdout should be empty, got %q", out)
		}
		mustEqual(t, filepath.Join(dir, "flagwire.toml"), "# old\n")
	})

	t.Run("--force rewrites the toml and does not duplicate .gitignore", func(t *testing.T) {
		dir := t.TempDir()
		mustWrite(t, filepath.Join(dir, "go.mod"), "module example.com/tiny\n\ngo 1.24\n")
		mustWrite(t, filepath.Join(dir, ".gitignore"), "bin/\n.flagwire/\n")

		out, _, code := runInitCaptured(t, dir, "force", "true", "flags-package", "pkg/featureflags")
		if code != ExitOK {
			t.Fatalf("exit %d: stdout %q", code, out)
		}
		data, _ := os.ReadFile(filepath.Join(dir, "flagwire.toml"))
		if !strings.Contains(string(data), `flags_package = "pkg/featureflags"`) {
			t.Fatalf("flagwire.toml = %q", data)
		}
		mustEqual(t, filepath.Join(dir, ".gitignore"), "bin/\n.flagwire/\n")
	})
}

// runInitCaptured runs runInit with --dir set to dir (plus any extra flag
// pairs), capturing stdout and stderr.
func runInitCaptured(t *testing.T, dir string, extra ...string) (stdout, stderr string, code int) {
	t.Helper()
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	initFlags(fs)
	if err := fs.Set("dir", dir); err != nil {
		t.Fatal(err)
	}
	for i := 0; i+1 < len(extra); i += 2 {
		if err := fs.Set(extra[i], extra[i+1]); err != nil {
			t.Fatal(err)
		}
	}

	oldOut, oldErr := os.Stdout, os.Stderr
	outR, outW, _ := os.Pipe()
	errR, errW, _ := os.Pipe()
	os.Stdout, os.Stderr = outW, errW
	code = runInit(fs, nil)
	outW.Close()
	errW.Close()
	os.Stdout, os.Stderr = oldOut, oldErr

	outData, _ := io.ReadAll(outR)
	errData, _ := io.ReadAll(errR)
	return string(outData), string(errData), code
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mustEqual(t *testing.T, path, want string) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	if !bytes.Equal(data, []byte(want)) {
		t.Fatalf("%s =\n%s\nwant:\n%s", path, data, want)
	}
}
