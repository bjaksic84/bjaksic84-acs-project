package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/manifest"
)

func TestBackupRecordAndRestore(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(a, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	created := filepath.Join(dir, "new.txt")

	b := newBackup()
	if err := b.record(a); err != nil {
		t.Fatal(err)
	}
	if err := b.record(created); err != nil {
		t.Fatal(err)
	}
	if err := b.record(a); err != nil { // recording twice is a no-op
		t.Fatal(err)
	}

	if err := os.WriteFile(a, []byte("changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(created, []byte("made"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := b.restore(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(a)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "original" {
		t.Fatalf("restored %q", data)
	}
	info, err := os.Stat(a)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode() != 0o600 {
		t.Fatalf("mode %v", info.Mode())
	}
	if _, err := os.Stat(created); !os.IsNotExist(err) {
		t.Fatal("created file not deleted")
	}
}

func TestApplyManifestAddsMissingKeys(t *testing.T) {
	dir := t.TempDir()
	m := &manifest.Manifest{Flags: map[string]json.RawMessage{}}
	b := newBackup()
	descs := map[string]string{
		"admin":   "Routes under /admin (2 routes)",
		"catalog": "Routes under /products (2 routes)",
	}
	if err := applyManifest(dir, b, m, true, descs); err != nil {
		t.Fatal(err)
	}

	got, err := manifest.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Flags) != 2 {
		t.Fatalf("flags: %v", got.Flags)
	}
	f, err := got.FlagOf("catalog")
	if err != nil {
		t.Fatal(err)
	}
	want := manifest.Flag{FlagType: "boolean", DefaultValue: true, Description: "Routes under /products (2 routes)"}
	if f != want {
		t.Fatalf("catalog: %+v", f)
	}
}

func TestApplyManifestKeepsExistingEntry(t *testing.T) {
	dir := t.TempDir()
	existing := json.RawMessage(`{"flagType":"string","defaultValue":true,"description":"old"}`)
	m := &manifest.Manifest{Flags: map[string]json.RawMessage{"admin": existing}}
	b := newBackup()
	descs := map[string]string{"admin": "new description", "catalog": "1 route"}
	if err := applyManifest(dir, b, m, true, descs); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(m.Flags["admin"], existing) {
		t.Fatalf("admin entry changed: %s", m.Flags["admin"])
	}
	if _, ok := m.Flags["catalog"]; !ok {
		t.Fatal("catalog not added")
	}
	if _, err := os.Stat(manifest.Path(dir)); err != nil {
		t.Fatal(err)
	}
}

func TestApplyManifestNoWriteWhenAllPresent(t *testing.T) {
	dir := t.TempDir()
	m := &manifest.Manifest{Flags: map[string]json.RawMessage{"admin": json.RawMessage(`{}`)}}
	b := newBackup()
	if err := applyManifest(dir, b, m, true, map[string]string{"admin": "x"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(manifest.Path(dir)); !os.IsNotExist(err) {
		t.Fatal("flags.json written though nothing changed")
	}
}
