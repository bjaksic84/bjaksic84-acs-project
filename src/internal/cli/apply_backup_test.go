package cli

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFirstMissingDir(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "internal"), 0o755); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, path, want string
	}{
		{"exists", "internal", ""},
		{"the module root", ".", ""},
		{"one level", "flags", "flags"},
		{"under an existing dir", "internal/flags", "internal/flags"},
		{"nested, parents missing", "pkg/a/flags", "pkg"},
		{"nested under an existing dir", "internal/x/flags", "internal/x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := firstMissingDir(dir, filepath.Join(dir, tt.path))
			if err != nil {
				t.Fatal(err)
			}
			want := ""
			if tt.want != "" {
				want = filepath.Join(dir, tt.want)
			}
			if got != want {
				t.Fatalf("firstMissingDir(%s) = %q, want %q", tt.path, got, want)
			}
		})
	}
}

// A nested flags_package whose parents don't exist: the rollback removes
// the parents MkdirAll made too (spec 6.6), not only the package directory.
func TestApplyGenRollbackRemovesCreatedParents(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "flagwire.toml"), []byte("flags_package = \"pkg/a/flags\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b := newBackup()
	if _, _, err := applyGen(dir, b, testManifest(t)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "pkg", "a", "flags", "flags.go")); err != nil {
		t.Fatalf("pkg/a/flags/flags.go not created: %v", err)
	}
	if err := b.restore(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "pkg")); !os.IsNotExist(err) {
		t.Fatalf("pkg/ left behind after the rollback (err %v)", err)
	}
}

// rollbackCapture runs rollback with stderr captured.
func rollbackCapture(t *testing.T, dir string, b *backup, cs *commitState, code int, err error) (int, string) {
	t.Helper()
	old := os.Stderr
	r, w, perr := os.Pipe()
	if perr != nil {
		t.Fatal(perr)
	}
	os.Stderr = w
	got := rollback(dir, b, cs, code, err)
	w.Close()
	os.Stderr = old
	out, _ := io.ReadAll(r)
	return got, string(out)
}

func TestRollback(t *testing.T) {
	t.Run("every change rolled back keeps the code", func(t *testing.T) {
		dir := t.TempDir()
		a := filepath.Join(dir, "a.go")
		if err := os.WriteFile(a, []byte("original"), 0o644); err != nil {
			t.Fatal(err)
		}
		b := newBackup()
		if err := b.record(a); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(a, []byte("changed"), 0o644); err != nil {
			t.Fatal(err)
		}
		code, stderr := rollbackCapture(t, dir, b, nil, ExitVerify, errors.New("verification failed: false"))
		if code != ExitVerify {
			t.Fatalf("code %d, want %d", code, ExitVerify)
		}
		if stderr != "flagwire: verification failed: false\n" {
			t.Fatalf("stderr %q", stderr)
		}
		if data, _ := os.ReadFile(a); string(data) != "original" {
			t.Fatalf("a.go = %q", data)
		}
	})
	t.Run("a failed restore exits 1 and restores the rest", func(t *testing.T) {
		dir := t.TempDir()
		gone := filepath.Join(dir, "gone", "b.go")
		kept := filepath.Join(dir, "c.go")
		if err := os.MkdirAll(filepath.Dir(gone), 0o755); err != nil {
			t.Fatal(err)
		}
		for _, p := range []string{gone, kept} {
			if err := os.WriteFile(p, []byte("original"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		made := filepath.Join(dir, "made.go") // created by apply
		b := newBackup()
		for _, p := range []string{gone, kept, made} {
			if err := b.record(p); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(made, []byte("new"), 0o644); err != nil {
			t.Fatal(err)
		}
		// b.go can't be written back: its directory is gone.
		if err := os.RemoveAll(filepath.Dir(gone)); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(kept, []byte("changed"), 0o644); err != nil {
			t.Fatal(err)
		}
		code, stderr := rollbackCapture(t, dir, b, nil, ExitVerify, errors.New("verification failed: false"))
		if code != ExitFail {
			t.Fatalf("code %d, want %d: exit 3 says every change was rolled back", code, ExitFail)
		}
		if !strings.HasPrefix(stderr, "flagwire: verification failed: false\nrollback failed: ") || !strings.Contains(stderr, "b.go") {
			t.Fatalf("stderr %q", stderr)
		}
		if data, _ := os.ReadFile(kept); string(data) != "original" {
			t.Fatalf("c.go = %q: one failed restore stopped the others", data)
		}
		if _, err := os.Stat(made); !os.IsNotExist(err) {
			t.Fatal("made.go left behind: one failed restore stopped the deletes")
		}
	})
}

// TestRestoreUnchanged: a recorded file whose write failed is as it was, so
// restore leaves it alone instead of failing on it the same way again.
func TestRestoreUnchanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.go")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	b := newBackup()
	if err := b.record(path); err != nil {
		t.Fatal(err)
	}
	if err := b.restore(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(old) {
		t.Fatalf("restore wrote a file that hadn't changed (modified %s)", info.ModTime())
	}
}
