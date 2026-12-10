package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/config"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/manifest"
)

func TestConfigLoad(t *testing.T) {
	tests := []struct {
		name string
		toml string
		want config.Config
	}{
		{
			name: "all keys set",
			toml: "# comment\nflags_package = \"custom/flags\"\nenv_prefix = \"MYAPP_\"\nproviders = [\"env\", \"ofrep\"]\n",
			want: config.Config{FlagsPackage: "custom/flags", EnvPrefix: "MYAPP_", Providers: []string{"env", "ofrep"}},
		},
		{
			name: "empty file keeps defaults",
			toml: "",
			want: config.Config{},
		},
		{
			name: "static provider not ofrep",
			toml: "providers = [\"static\"]\n",
			want: config.Config{Providers: []string{"static"}},
		},
		{
			name: "verify commands",
			toml: "providers = [\"env\"]\n\n[verify]\ncommands = [\"go build ./...\", \"go vet ./...\"]\n",
			want: config.Config{Providers: []string{"env"}, Verify: config.Verify{Commands: &[]string{"go build ./...", "go vet ./..."}}},
		},
		{
			name: "multi-line commands with a trailing comment",
			toml: "[verify]\ncommands = [\n\t\"go build ./...\", # first\n\t\"false\",\n]\n",
			want: config.Config{Verify: config.Verify{Commands: &[]string{"go build ./...", "false"}}},
		},
		{
			name: "explicit empty commands list",
			toml: "[verify]\ncommands = []\n",
			want: config.Config{Verify: config.Verify{Commands: &[]string{}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "flagwire.toml"), []byte(tt.toml), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := config.Load(dir)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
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

func TestApplyGenWritesPackage(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "flagwire.toml"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "internal"), 0o755); err != nil {
		t.Fatal(err)
	}
	m := testManifest(t)
	line, _, err := applyGen(dir, newBackup(), m)
	if err != nil {
		t.Fatal(err)
	}
	if line != "generated internal/flags (flags.go, setup.go)" {
		t.Fatalf("line %q", line)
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
	line, _, err := applyGen(dir, newBackup(), testManifest(t))
	if err != nil {
		t.Fatal(err)
	}
	if line != "generated featureflags (flags.go, setup.go)" {
		t.Fatalf("line %q", line)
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
	if _, _, err := applyGen(dir, b, testManifest(t)); err != nil {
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
	if _, _, err := applyGen(dir, b, testManifest(t)); err != nil {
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

// A rerun of applyGen over an unchanged package changes nothing and leaves
// the backup empty (spec 6.5 Idempotence).
func TestApplyGenUnchangedRecordsNothing(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "flagwire.toml"), []byte(""), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := applyGen(dir, newBackup(), testManifest(t)); err != nil {
		t.Fatal(err)
	}
	b := newBackup()
	line, _, err := applyGen(dir, b, testManifest(t))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(line, "generated ") {
		t.Fatalf("line %q", line)
	}
	if len(b.originals) != 0 || len(b.created) != 0 {
		t.Fatalf("unchanged gen touched the backup: %d originals, %v created", len(b.originals), b.created)
	}
}
