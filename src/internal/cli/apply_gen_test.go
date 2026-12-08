package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/manifest"
)

func TestApplyConfigOf(t *testing.T) {
	tests := []struct {
		name string
		toml string
		want applyConfig
	}{
		{
			name: "all keys set",
			toml: "# comment\nflags_package = \"custom/flags\"\nenv_prefix = \"MYAPP_\"\nproviders = \"ofrep\"\n",
			want: applyConfig{flagsPackage: "custom/flags", envPrefix: "MYAPP_", ofrep: true},
		},
		{
			name: "empty file keeps defaults",
			toml: "",
			want: applyConfig{},
		},
		{
			name: "static provider not ofrep",
			toml: "providers = \"static\"\n",
			want: applyConfig{ofrep: false},
		},
		{
			name: "unquoted values",
			toml: "flags_package = internal/flags\nenv_prefix = FLAG_\n",
			want: applyConfig{flagsPackage: "internal/flags", envPrefix: "FLAG_"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "flagwire.toml"), []byte(tt.toml), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := applyConfigOf(dir)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func testManifest(t *testing.T) *manifest.Manifest {
	t.Helper()
	m := &manifest.Manifest{Flags: map[string]json.RawMessage{
		"catalog": json.RawMessage(`{"flagType":"boolean","defaultValue":true,"description":"Routes under /products (2 routes)"}`),
		"admin":   json.RawMessage(`{"flagType":"boolean","defaultValue":false,"description":"Routes under /admin (2 routes)"}`),
	}}
	return m
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()

	fn()

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err := buf.ReadFrom(r); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestApplyGenWritesPackage(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "flagwire.toml"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "internal"), 0o755); err != nil {
		t.Fatal(err)
	}
	m := testManifest(t)
	out := captureStdout(t, func() {
		if err := applyGen(dir, newBackup(), m); err != nil {
			t.Fatal(err)
		}
	})
	if out != "generated internal/flags (flags.go, setup.go)\n" {
		t.Fatalf("stdout %q", out)
	}

	flagsGo, err := os.ReadFile(filepath.Join(dir, "internal/flags/flags.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`Admin   = "admin"`,
		`Catalog = "catalog"`,
		`const (`,
	} {
		if !strings.Contains(string(flagsGo), want) {
			t.Fatalf("flags.go missing %q:\n%s", want, flagsGo)
		}
	}
	if strings.Index(string(flagsGo), `Admin   = "admin"`) > strings.Index(string(flagsGo), `Catalog = "catalog"`) {
		t.Fatalf("flags.go not sorted:\n%s", flagsGo)
	}

	setupGo, err := os.ReadFile(filepath.Join(dir, "internal/flags/setup.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"FLAG_ADMIN"`, `"FLAG_CATALOG"`} {
		if !strings.Contains(string(setupGo), want) {
			t.Fatalf("setup.go missing %q:\n%s", want, setupGo)
		}
	}
}

func TestApplyGenCustomPackageAndEnvPrefix(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "flagwire.toml"), []byte("flags_package = \"featureflags\"\nenv_prefix = \"SHOP_\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := captureStdout(t, func() {
		if err := applyGen(dir, newBackup(), testManifest(t)); err != nil {
			t.Fatal(err)
		}
	})
	if out != "generated featureflags (flags.go, setup.go)\n" {
		t.Fatalf("stdout %q", out)
	}
	setupGo, err := os.ReadFile(filepath.Join(dir, "featureflags/setup.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(setupGo), `"SHOP_ADMIN"`) {
		t.Fatalf("setup.go missing SHOP_ADMIN:\n%s", setupGo)
	}
}

func TestApplyGenBacksUpExistingFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "flagwire.toml"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	pkgDir := filepath.Join(dir, "internal/flags")
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	sentinel := []byte("sentinel original\n")
	for _, name := range []string{"flags.go", "setup.go"} {
		if err := os.WriteFile(filepath.Join(pkgDir, name), sentinel, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	b := newBackup()
	if err := applyGen(dir, b, testManifest(t)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkgDir, "flags.go"), []byte("clobbered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := b.restore(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(pkgDir, "flags.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, sentinel) {
		t.Fatalf("flags.go not restored: %q", data)
	}
}

func TestApplyGenRemembersCreatedDir(t *testing.T) {
	dir := t.TempDir() // no internal/ dir, no flagwire.toml
	if err := os.WriteFile(filepath.Join(dir, "flagwire.toml"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	b := newBackup()
	if err := applyGen(dir, b, testManifest(t)); err != nil {
		t.Fatal(err)
	}
	pkgDir := filepath.Join(dir, "flags") // default when internal/ is absent
	if _, err := os.Stat(filepath.Join(pkgDir, "flags.go")); err != nil {
		t.Fatalf("flags/flags.go not created: %v", err)
	}
	if err := b.restore(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(pkgDir); !os.IsNotExist(err) {
		t.Fatalf("created dir %s not removed", pkgDir)
	}
}
