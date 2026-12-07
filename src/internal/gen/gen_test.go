package gen

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const goldenRoot = "../../../tests/golden/flags"

func TestConstName(t *testing.T) {
	cases := []struct{ key, want string }{
		{"admin", "Admin"},
		{"qr-code", "QrCode"},
		{"dark-mode-fast-path", "DarkModeFastPath"},
		{"reports-job", "ReportsJob"},
		{"glas-admin", "GlasAdmin"},
		{"login", "Login"},
	}
	for _, c := range cases {
		if got := ConstName(c.key); got != c.want {
			t.Errorf("ConstName(%q) = %q, want %q", c.key, got, c.want)
		}
	}
}

func TestValidateKeys(t *testing.T) {
	cases := []struct {
		keys []string
		want string // empty means no error
	}{
		{[]string{}, ""},
		{[]string{"admin", "qr-code"}, ""},
		{[]string{"admin"}, ""},
		{[]string{"2fa"}, `flag key "2fa" can't name a Go constant; choose another key`},
		{[]string{""}, `flag key "" can't name a Go constant; choose another key`},
		{[]string{"beta.v2"}, `flag key "beta.v2" can't name a Go constant; choose another key`},
		{[]string{"_secret"}, `flag key "_secret" can't name a Go constant; choose another key`},
		{[]string{"-", ""}, `flag key "" can't name a Go constant; choose another key`},
		{[]string{"zeta", "2fa"}, `flag key "2fa" can't name a Go constant; choose another key`},
		{[]string{"beta-2", "beta2"}, `flag keys "beta-2" and "beta2" both name the constant Beta2; choose another key`},
		{[]string{"beta2", "beta-2"}, `flag keys "beta-2" and "beta2" both name the constant Beta2; choose another key`},
		{[]string{"dark-mode", "darkmode"}, ""}, // DarkMode and Darkmode are different constants
	}
	for _, c := range cases {
		err := ValidateKeys(c.keys)
		got := ""
		if err != nil {
			got = err.Error()
		}
		if got != c.want {
			t.Errorf("ValidateKeys(%v) = %q, want %q", c.keys, got, c.want)
		}
	}
}

func TestRenderFlagsGoLineBreaks(t *testing.T) {
	got, err := RenderFlagsGo([]Flag{
		{Key: "admin", Description: "First line\nSecond line\rThird line\r\nFourth line"},
	})
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	wantLine := `Admin = "admin" // First line Second line Third line Fourth line`
	if !bytes.Contains(got, []byte("\t"+wantLine)) {
		t.Errorf("flags.go does not contain %q:\n%s", wantLine, got)
	}
}

func TestEnvName(t *testing.T) {
	cases := []struct{ key, prefix, want string }{
		{"admin", "FLAG_", "FLAG_ADMIN"},
		{"qr-code", "FLAG_", "FLAG_QR_CODE"},
		{"dark-mode-fast-path", "FLAG_", "FLAG_DARK_MODE_FAST_PATH"},
		{"login", "ACME_", "ACME_LOGIN"},
	}
	for _, c := range cases {
		if got := EnvName(c.key, c.prefix); got != c.want {
			t.Errorf("EnvName(%q, %q) = %q, want %q", c.key, c.prefix, got, c.want)
		}
	}
}

var constLineRe = regexp.MustCompile(`^\t(\w+)\s*=\s*"([^"]*)"(\s+//\s*(.*))?$`)

// flagsFromGoldenFlagsGo extracts the manifest keys and descriptions from a
// golden flags.go: the const block holds one line per key, with the
// description as a trailing comment when present.
func flagsFromGoldenFlagsGo(src string) ([]Flag, error) {
	var flags []Flag
	inBlock := false
	for _, line := range strings.Split(src, "\n") {
		if strings.TrimSpace(line) == "const (" {
			inBlock = true
			continue
		}
		if inBlock && strings.TrimSpace(line) == ")" {
			break
		}
		if !inBlock {
			continue
		}
		m := constLineRe.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("unparsed const line %q", line)
		}
		flags = append(flags, Flag{Key: m[2], Description: strings.TrimSpace(m[4])})
	}
	if !inBlock {
		return nil, fmt.Errorf("no const block in golden flags.go")
	}
	return flags, nil
}

func goldenCaseDirs(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(goldenRoot)
	if err != nil {
		t.Fatalf("read golden root %s: %v", goldenRoot, err)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	if len(dirs) == 0 {
		t.Fatalf("no golden case dirs in %s", goldenRoot)
	}
	return dirs
}

func firstDiff(a, b []byte) string {
	al := strings.Split(string(a), "\n")
	bl := strings.Split(string(b), "\n")
	for i := 0; i < len(al) && i < len(bl); i++ {
		if al[i] != bl[i] {
			return fmt.Sprintf("line %d: got %q, want %q", i+1, al[i], bl[i])
		}
	}
	if len(al) != len(bl) {
		return fmt.Sprintf("length: got %d lines, want %d lines", len(al), len(bl))
	}
	return ""
}

func TestRenderFlagsGoGolden(t *testing.T) {
	for _, name := range goldenCaseDirs(t) {
		path := filepath.Join(goldenRoot, name, "flags.go")
		golden, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		flags, err := flagsFromGoldenFlagsGo(string(golden))
		if err != nil {
			t.Fatalf("case %s: %v", name, err)
		}
		got, err := RenderFlagsGo(flags)
		if err != nil {
			t.Fatalf("case %s: render: %v", name, err)
		}
		if !bytes.Equal(got, golden) {
			t.Errorf("case %s: flags.go differs:\n%s\n--- got ---\n%s", name, firstDiff(got, golden), string(got))
		}
	}
}

func TestRenderSetupGoGolden(t *testing.T) {
	for _, name := range goldenCaseDirs(t) {
		flagsPath := filepath.Join(goldenRoot, name, "flags.go")
		setupPath := filepath.Join(goldenRoot, name, "setup.go")
		flagsGolden, err := os.ReadFile(flagsPath)
		if err != nil {
			t.Fatalf("read %s: %v", flagsPath, err)
		}
		setupGolden, err := os.ReadFile(setupPath)
		if err != nil {
			t.Fatalf("read %s: %v", setupPath, err)
		}
		flags, err := flagsFromGoldenFlagsGo(string(flagsGolden))
		if err != nil {
			t.Fatalf("case %s: %v", name, err)
		}
		got, err := RenderSetupGo(flags, "FLAG_")
		if err != nil {
			t.Fatalf("case %s: render: %v", name, err)
		}
		if !bytes.Equal(got, setupGolden) {
			t.Errorf("case %s: setup.go differs:\n%s\n--- got ---\n%s", name, firstDiff(got, setupGolden), string(got))
		}
	}
}

func TestRenderOFREPGoGolden(t *testing.T) {
	path := filepath.Join(goldenRoot, "setup_ofrep.go")
	golden, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	got, err := RenderOFREPGo()
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !bytes.Equal(got, golden) {
		t.Errorf("setup_ofrep.go differs:\n%s\n--- got ---\n%s", firstDiff(got, golden), string(got))
	}
}
