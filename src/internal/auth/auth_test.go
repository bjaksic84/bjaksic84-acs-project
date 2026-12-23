package auth

import (
	"os"
	"path/filepath"
	"testing"
)

func TestToken(t *testing.T) {
	t.Run("env var wins over the stored token", func(t *testing.T) {
		dir := t.TempDir()
		writeCreds(t, dir, "ghp_from_file")
		t.Setenv("FLAGWIRE_GITHUB_TOKEN", "ghp_from_env")
		t.Setenv("FLAGWIRE_KEYRING", "file")
		t.Setenv("FLAGWIRE_CONFIG_DIR", dir)
		if got := Token(); got != "ghp_from_env" {
			t.Errorf("Token() = %q, want ghp_from_env", got)
		}
	})

	t.Run("file credential when FLAGWIRE_KEYRING=file", func(t *testing.T) {
		dir := t.TempDir()
		writeCreds(t, dir, "ghp_from_file")
		t.Setenv("FLAGWIRE_GITHUB_TOKEN", "")
		t.Setenv("FLAGWIRE_KEYRING", "file")
		t.Setenv("FLAGWIRE_CONFIG_DIR", dir)
		if got := Token(); got != "ghp_from_file" {
			t.Errorf("Token() = %q, want ghp_from_file", got)
		}
	})

	t.Run("neither set, neither stored", func(t *testing.T) {
		t.Setenv("FLAGWIRE_GITHUB_TOKEN", "")
		t.Setenv("FLAGWIRE_KEYRING", "")
		t.Setenv("FLAGWIRE_CONFIG_DIR", t.TempDir())
		if got := Token(); got != "" {
			t.Errorf("Token() = %q, want empty", got)
		}
	})
}

func writeCreds(t *testing.T, dir, token string) {
	t.Helper()
	data := []byte(`{"github":{"token":"` + token + `","login":"octo"}}`)
	if err := os.WriteFile(filepath.Join(dir, "credentials.json"), data, 0o600); err != nil {
		t.Fatalf("writing credentials.json: %v", err)
	}
}
