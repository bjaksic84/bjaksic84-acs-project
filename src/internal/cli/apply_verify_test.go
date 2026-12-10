package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/config"
)

func TestTailLines(t *testing.T) {
	tests := []struct {
		name string
		s    string
		n    int
		want string
	}{
		{"shorter than n", "a\nb\n", 30, "a\nb"},
		{"exactly n", "a\nb\nc", 2, "b\nc"},
		{"more than n", "a\nb\nc\nd", 2, "c\nd"},
		{"empty", "", 30, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tailLines(tt.s, tt.n); got != tt.want {
				t.Fatalf("tailLines(%q, %d) = %q, want %q", tt.s, tt.n, got, tt.want)
			}
		})
	}
}

func TestVerifyCommandsOf(t *testing.T) {
	if got := verifyCommandsOf(config.Config{}); len(got) != 3 || got[0] != "go build ./..." || got[2] != "go test ./..." {
		t.Fatalf("default commands = %q, want the init template's three", got)
	}
	one := []string{"go build ./..."}
	custom := config.Config{Verify: config.Verify{Commands: &one}}
	if got := verifyCommandsOf(custom); len(got) != 1 || got[0] != "go build ./..." {
		t.Fatalf("custom commands = %q", got)
	}
	// An explicit `commands = []` verifies nothing (spec 5.1), not the
	// template's three.
	empty := []string{}
	if got := verifyCommandsOf(config.Config{Verify: config.Verify{Commands: &empty}}); len(got) != 0 {
		t.Fatalf("explicit empty commands = %q, want none", got)
	}
}

// TestApplyStep7 runs step 7 against a fake module: a failing command
// yields the 6.6 error (message plus the last 30 lines), and a passing
// run returns the exact `verified:` line.
func TestApplyStep7(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.24\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("failing command", func(t *testing.T) {
		_, err := applyStep7(dir, []string{"definitely-not-a-binary-xyz x"})
		if err == nil {
			t.Fatal("applyStep7 succeeded, want the verification failure")
		}
		if !strings.Contains(err.Error(), "verification failed: definitely-not-a-binary-xyz x\n") {
			t.Fatalf("error %q", err)
		}
	})

	t.Run("passing run", func(t *testing.T) {
		line, err := applyStep7(dir, []string{"go version"})
		if err != nil {
			t.Fatalf("applyStep7: %v", err)
		}
		if want := "verified: go version"; line != want {
			t.Fatalf("line %q, want %q", line, want)
		}
	})

	t.Run("commands joined by &&", func(t *testing.T) {
		line, err := applyStep7(dir, []string{"go version", "go env GOOS"})
		if err != nil {
			t.Fatalf("applyStep7: %v", err)
		}
		if want := "verified: go version && go env GOOS"; line != want {
			t.Fatalf("line %q, want %q", line, want)
		}
	})
}
