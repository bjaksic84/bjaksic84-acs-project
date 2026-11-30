package cli

import (
	"bytes"
	"flag"
	"io"
	"os"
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

func TestHelpListsEveryCommand(t *testing.T) {
	_, out, _ := capture(t, []string{"help"})
	for _, c := range commands() {
		if !strings.Contains(out, "\n  "+c.name+"  ") {
			t.Errorf("help does not list %q as '  %s  <desc>'", c.name, c.name)
		}
	}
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
