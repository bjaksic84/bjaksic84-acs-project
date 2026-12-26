package auth

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/zalando/go-keyring"
)

// init uses the in-memory mock keychain for every test (never the real
// OS keychain).
func init() { keyring.MockInit() }

func TestToken(t *testing.T) {
	keyring.MockInit()
	t.Run("env var wins over the stored token", func(t *testing.T) {
		dir := t.TempDir()
		writeCreds(t, dir, "ghp_from_file")
		t.Setenv("FLAGWIRE_GITHUB_TOKEN", "ghp_from_env")
		t.Setenv("FLAGWIRE_KEYRING", "file")
		t.Setenv("FLAGWIRE_CONFIG_DIR", dir)
		got, err := Token()
		if err != nil || got != "ghp_from_env" {
			t.Errorf("Token() = (%q, %v), want (ghp_from_env, nil)", got, err)
		}
	})

	t.Run("file credential when FLAGWIRE_KEYRING=file", func(t *testing.T) {
		dir := t.TempDir()
		writeCreds(t, dir, "ghp_from_file")
		t.Setenv("FLAGWIRE_GITHUB_TOKEN", "")
		t.Setenv("FLAGWIRE_KEYRING", "file")
		t.Setenv("FLAGWIRE_CONFIG_DIR", dir)
		got, err := Token()
		if err != nil || got != "ghp_from_file" {
			t.Errorf("Token() = (%q, %v), want (ghp_from_file, nil)", got, err)
		}
	})

	t.Run("neither set, neither stored", func(t *testing.T) {
		keyring.MockInit()
		t.Setenv("FLAGWIRE_GITHUB_TOKEN", "")
		t.Setenv("FLAGWIRE_KEYRING", "")
		t.Setenv("FLAGWIRE_CONFIG_DIR", t.TempDir())
		got, err := Token()
		if err != nil || got != "" {
			t.Errorf("Token() = (%q, %v), want (\"\", nil)", got, err)
		}
	})
}

func TestFileStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("FLAGWIRE_KEYRING", "file")
	t.Setenv("FLAGWIRE_CONFIG_DIR", dir)

	// An existing credentials.json with the wrong mode.
	p := filepath.Join(dir, "credentials.json")
	old := []byte(`{"github":{"token":"old","login":"old"}}`)
	if err := os.WriteFile(p, old, 0o644); err != nil {
		t.Fatalf("writing old credentials.json: %v", err)
	}

	if err := Save(Cred{Token: "ghp_new", Login: "octo"}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	info, err := os.Stat(p)
	if err != nil {
		t.Fatalf("stat credentials.json: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("credentials.json mode = %o, want 0600", perm)
	}

	c, ok, err := Load()
	if err != nil || !ok {
		t.Fatalf("Load = (%+v, %v, %v), want stored credential", c, ok, err)
	}
	if c.Token != "ghp_new" || c.Login != "octo" {
		t.Errorf("Load credential = %+v, want {Token:ghp_new Login:octo}", c)
	}

	if err := Delete(); err != nil {
		t.Fatalf("first Delete: %v", err)
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Errorf("credentials.json still present after Delete (err=%v)", err)
	}
	if err := Delete(); err != nil {
		t.Fatalf("second Delete (nothing stored): %v", err)
	}
}

func TestKeychainRoundTrip(t *testing.T) {
	keyring.MockInit()
	t.Setenv("FLAGWIRE_KEYRING", "")
	t.Setenv("FLAGWIRE_GITHUB_TOKEN", "")

	if err := Save(Cred{Token: "ghp_kc", Login: "octo"}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	tok, err := Token()
	if err != nil || tok != "ghp_kc" {
		t.Fatalf("Token() = (%q, %v), want (ghp_kc, nil)", tok, err)
	}
	c, ok, err := Load()
	if err != nil || !ok || c.Login != "octo" {
		t.Fatalf("Load = (%+v, %v, %v), want stored credential", c, ok, err)
	}
	if err := Delete(); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := Delete(); err != nil {
		t.Fatalf("second Delete (nothing stored): %v", err)
	}
	c, ok, err = Load()
	if err != nil || ok {
		t.Fatalf("Load after Delete = (%+v, %v, %v), want nothing stored", c, ok, err)
	}
}

func TestDefaultDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("FLAGWIRE_KEYRING", "file")
	t.Setenv("FLAGWIRE_CONFIG_DIR", "")
	t.Setenv("FLAGWIRE_GITHUB_TOKEN", "")

	if err := Save(Cred{Token: "ghp_def", Login: "octo"}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	base := filepath.Join(home, ".config")
	if runtime.GOOS == "darwin" {
		base = filepath.Join(home, "Library", "Application Support")
	}
	p := filepath.Join(base, "flagwire", "credentials.json")
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("credentials.json not at %s (the file's folder must be flagwire): %v", p, err)
	}
	c, ok, err := Load()
	if err != nil || !ok {
		t.Fatalf("Load = (%+v, %v, %v), want the stored credential", c, ok, err)
	}
}

func writeCreds(t *testing.T, dir, token string) {
	t.Helper()
	data := []byte(`{"github":{"token":"` + token + `","login":"octo"}}`)
	if err := os.WriteFile(filepath.Join(dir, "credentials.json"), data, 0o600); err != nil {
		t.Fatalf("writing credentials.json: %v", err)
	}
}
