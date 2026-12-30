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

// capture runs Main with the given args and returns its exit code plus what
// it wrote to stdout and stderr.
func capture(t *testing.T, args []string) (code int, stdout, stderr string) {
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
	code = Main(args)
	wOut.Close()
	wErr.Close()
	os.Stdout, os.Stderr = oldOut, oldErr
	var bOut, bErr bytes.Buffer
	_, _ = io.Copy(&bOut, rOut)
	_, _ = io.Copy(&bErr, rErr)
	return code, bOut.String(), bErr.String()
}

func TestMain(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string // substring of stdout
		wantErr  string // exact stderr
	}{
		{name: "version", args: []string{"version"}, wantCode: ExitOK, wantOut: "flagwire dev\n"},
		{name: "help", args: []string{"help"}, wantCode: ExitOK, wantOut: "  scan  "},
		{name: "dash help", args: []string{"-h"}, wantCode: ExitOK, wantOut: "  apply  "},
		{name: "double dash help", args: []string{"--help"}, wantCode: ExitOK, wantOut: "  init  "},
		{
			name:     "bare invocation prints usage and exits 2",
			args:     nil,
			wantCode: ExitUsage,
			wantOut:  "  scan  ",
		},
		{
			name:     "unknown command",
			args:     []string{"frobnicate"},
			wantCode: ExitUsage,
			wantErr:  `flagwire: unknown command "frobnicate"`,
		},
		{name: "top-level unknown flag", args: []string{"-x"}, wantCode: ExitUsage, wantErr: `flagwire: unknown flag "-x"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errOut := capture(t, tc.args)
			if code != tc.wantCode {
				t.Fatalf("exit code = %d, want %d (stdout %q, stderr %q)", code, tc.wantCode, out, errOut)
			}
			if tc.wantOut != "" && !strings.Contains(out, tc.wantOut) {
				t.Errorf("stdout does not contain %q:\n%s", tc.wantOut, out)
			}
			if tc.wantErr != "" && strings.TrimSuffix(errOut, "\n") != tc.wantErr {
				t.Errorf("stderr = %q, want %q", errOut, tc.wantErr)
			}
		})
	}
}

func TestNoArguments(t *testing.T) {
	for _, name := range []string{"init", "scan", "propose", "status", "pr", "version"} {
		t.Run(name, func(t *testing.T) {
			code, out, errOut := capture(t, []string{name, "extra"})
			want := "flagwire: " + name + " takes no arguments\n"
			if code != ExitUsage {
				t.Fatalf("exit code = %d, want %d (stdout %q, stderr %q)", code, ExitUsage, out, errOut)
			}
			if errOut != want {
				t.Errorf("stderr = %q, want %q", errOut, want)
			}
			if out != "" {
				t.Errorf("stdout = %q, want empty", out)
			}
		})
	}
}

func TestHelpListsEveryCommand(t *testing.T) {
	_, out, _ := capture(t, []string{"help"})
	for _, c := range commands() {
		if !strings.Contains(out, "\n  "+c.name+"  ") {
			t.Errorf("help does not list %q as '  %s  <desc>'", c.name, c.name)
		}
	}
}

func TestModulePreconditions(t *testing.T) {
	empty := t.TempDir() // a directory that is not a Go module
	mod := t.TempDir()   // a Go module that flagwire has not initialised
	if err := os.WriteFile(filepath.Join(mod, "go.mod"), []byte("module example.com/x\n\ngo 1.27.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name    string
		args    []string
		wantErr string // substring of stderr
	}{
		{name: "scan outside a module", args: []string{"scan", "--dir", empty}, wantErr: "no go.mod in"},
		{name: "init outside a module", args: []string{"init", "--dir", empty}, wantErr: "no go.mod in"},
		{
			name:    "propose before init",
			args:    []string{"propose", "--dir", mod, "--no-llm"},
			wantErr: "flagwire is not initialised in " + mod + "; run flagwire init",
		},
		{name: "status before init", args: []string{"status", "--dir", mod}, wantErr: "run flagwire init"},
		{name: "apply before init", args: []string{"apply", "--dir", mod, "admin"}, wantErr: "run flagwire init"},
		{name: "adopt before init", args: []string{"adopt", "--dir", mod, "FEATURE_X"}, wantErr: "run flagwire init"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errOut := capture(t, tc.args)
			if code != ExitNoModule {
				t.Fatalf("exit code = %d, want %d (stdout %q, stderr %q)", code, ExitNoModule, out, errOut)
			}
			if !strings.Contains(errOut, tc.wantErr) {
				t.Errorf("stderr = %q, want it to contain %q", errOut, tc.wantErr)
			}
		})
	}
}

func TestModelConfigured(t *testing.T) {
	t.Run("no flagwire.toml", func(t *testing.T) {
		ok, err := modelConfigured(t.TempDir())
		if err != nil {
			t.Fatalf("modelConfigured: %v", err)
		}
		if ok {
			t.Fatal("modelConfigured = true without flagwire.toml")
		}
	})
	t.Run("commented [llm]", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "flagwire.toml"),
			[]byte("module = \"example.com/x\"\n\n# [llm]\n# base_url = \"http://127.0.0.1:1234/v1\"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		ok, err := modelConfigured(dir)
		if err != nil {
			t.Fatalf("modelConfigured: %v", err)
		}
		if ok {
			t.Fatal("modelConfigured = true with only a commented [llm] table")
		}
	})
	t.Run("uncommented [llm]", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "flagwire.toml"),
			[]byte("module = \"example.com/x\"\n\n[llm]\nbase_url = \"http://127.0.0.1:1234/v1\"\nmodel = \"qwen3.8-27b-gsq-rco\"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		ok, err := modelConfigured(dir)
		if err != nil {
			t.Fatalf("modelConfigured: %v", err)
		}
		if !ok {
			t.Fatal("modelConfigured = false with an [llm] table")
		}
	})
	t.Run("environment variable", func(t *testing.T) {
		t.Setenv("FLAGWIRE_LLM_BASE_URL", "http://127.0.0.1:1234/v1")
		ok, err := modelConfigured(t.TempDir())
		if err != nil {
			t.Fatalf("modelConfigured: %v", err)
		}
		if !ok {
			t.Fatal("modelConfigured = false with FLAGWIRE_LLM_BASE_URL set")
		}
	})
	t.Run("bad flagwire.toml", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "flagwire.toml"),
			[]byte("module = \n"), 0o644); err != nil {
			t.Fatal(err)
		}
		ok, err := modelConfigured(dir)
		if err == nil {
			t.Fatalf("modelConfigured: expected an error for a bad flagwire.toml, got %v", ok)
		}
		if !strings.HasPrefix(err.Error(), "flagwire.toml:") {
			t.Errorf("error = %q, want it to start with %q", err, "flagwire.toml:")
		}
	})
}

func TestProposeWithoutModelConfigured(t *testing.T) {
	// A Go module with one route; init leaves [llm] commented out, so a
	// plain propose must fall back to the heuristic (spec 6.4).
	mod := t.TempDir()
	if err := os.WriteFile(filepath.Join(mod, "go.mod"), []byte("module example.com/x\n\ngo 1.27.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := "package main\n\nimport (\n\t\"net/http\"\n\t\"os\"\n)\n\nfunc main() {\n\tmux := http.NewServeMux()\n\tmux.HandleFunc(\"/admin/orders\", func(w http.ResponseWriter, r *http.Request) {})\n\tif err := http.ListenAndServe(\":\"+os.Getenv(\"PORT\"), mux); err != nil {\n\t\tpanic(err)\n\t}\n}\n"
	if err := os.WriteFile(filepath.Join(mod, "main.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	code, _, errOut := capture(t, []string{"init", "--dir", mod})
	if code != ExitOK {
		t.Fatalf("init: exit code = %d, want %d (stderr %q)", code, ExitOK, errOut)
	}

	t.Run("plain propose uses the heuristic", func(t *testing.T) {
		code, out, errOut := capture(t, []string{"propose", "--dir", mod})
		if code != ExitOK {
			t.Fatalf("propose: exit code = %d, want %d (stdout %q, stderr %q)", code, ExitOK, out, errOut)
		}
		if !strings.Contains(out, "admin  Routes under /admin (1 route)") {
			t.Errorf("stdout = %q, want it to contain the heuristic line", out)
		}
		data, err := os.ReadFile(filepath.Join(mod, ".flagwire", "proposals.json"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), `"source": "heuristic"`) {
			t.Errorf("proposals.json = %s, want source heuristic", data)
		}
	})

	t.Run("plain propose with a base URL but no model", func(t *testing.T) {
		t.Setenv("FLAGWIRE_LLM_BASE_URL", "http://127.0.0.1:1234/v1")
		code, out, errOut := capture(t, []string{"propose", "--dir", mod})
		if code != ExitFail {
			t.Fatalf("propose: exit code = %d, want %d (stdout %q, stderr %q)", code, ExitFail, out, errOut)
		}
		if !strings.Contains(errOut, "no model name; set model in [llm] or FLAGWIRE_LLM_MODEL") {
			t.Errorf("stderr = %q, want the no-model-name message", errOut)
		}
		code, out, errOut = capture(t, []string{"propose", "--no-llm", "--dir", mod})
		if code != ExitOK {
			t.Fatalf("propose --no-llm: exit code = %d, want %d (stdout %q, stderr %q)", code, ExitOK, out, errOut)
		}
		if !strings.Contains(out, "admin  Routes under /admin (1 route)") {
			t.Errorf("stdout = %q, want the heuristic line", out)
		}
	})
}

func TestSplitFlags(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		wantDir string
		wantPos []string
		wantErr bool
	}{
		{name: "no args", args: nil, wantDir: "."},
		{name: "flag before positional", args: []string{"--dir", "shop", "admin"}, wantDir: "shop", wantPos: []string{"admin"}},
		{name: "flag after positional", args: []string{"admin", "--dir", "shop"}, wantDir: "shop", wantPos: []string{"admin"}},
		{name: "equals form", args: []string{"--dir=shop"}, wantDir: "shop"},
		{
			name:    "flags interleaved with positionals",
			args:    []string{"--dir", "a", "one", "--flag", "two"},
			wantDir: "a",
			wantPos: []string{"one", "two"},
		},
		{name: "unknown flag", args: []string{"--nope"}, wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fs := flag.NewFlagSet("test", flag.ContinueOnError)
			dir := fs.String("dir", ".", "")
			fs.Bool("flag", false, "")
			pos, err := splitFlags(fs, tc.args)
			if tc.wantErr != (err != nil) {
				t.Fatalf("error = %v, want error %v", err, tc.wantErr)
			}
			if err != nil {
				return
			}
			if *dir != tc.wantDir {
				t.Errorf("--dir = %q, want %q", *dir, tc.wantDir)
			}
			if len(pos) != len(tc.wantPos) {
				t.Fatalf("positionals = %v, want %v", pos, tc.wantPos)
			}
			for i := range pos {
				if pos[i] != tc.wantPos[i] {
					t.Fatalf("positionals = %v, want %v", pos, tc.wantPos)
				}
			}
		})
	}
}
