package auth

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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
	t.Setenv("XDG_CONFIG_HOME", "") // on Linux it comes before HOME, and CI sets it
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

// TestUnreadableStorage: storage that can't be read is an error with its
// reason, never "nothing stored" (spec 7.4), from Load and from Token.
func TestUnreadableStorage(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, dir string)
		want  string
	}{
		{"no keychain", func(t *testing.T, _ string) {
			t.Setenv("FLAGWIRE_KEYRING", "")
			keyring.MockInitWithError(errors.New("no keychain here"))
		}, "no keychain here"},
		{"keychain entry that isn't JSON", func(t *testing.T, _ string) {
			t.Setenv("FLAGWIRE_KEYRING", "")
			if err := keyring.Set("flagwire", "github", "ghp_bare"); err != nil {
				t.Fatal(err)
			}
		}, "stored credential is not JSON"},
		{"file that isn't JSON", func(t *testing.T, dir string) {
			if err := os.WriteFile(filepath.Join(dir, "credentials.json"), []byte("ghp_bare"), 0o600); err != nil {
				t.Fatal(err)
			}
		}, "credentials.json is not JSON"},
		{"credentials.json is a folder", func(t *testing.T, dir string) {
			if err := os.Mkdir(filepath.Join(dir, "credentials.json"), 0o700); err != nil {
				t.Fatal(err)
			}
		}, "is a directory"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			keyring.MockInit()
			t.Cleanup(keyring.MockInit)
			dir := t.TempDir()
			t.Setenv("FLAGWIRE_KEYRING", "file")
			t.Setenv("FLAGWIRE_CONFIG_DIR", dir)
			t.Setenv("FLAGWIRE_GITHUB_TOKEN", "")
			tc.setup(t, dir)
			if c, ok, err := Load(); err == nil || ok || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Load = (%+v, %v, %v), want an error with %q", c, ok, err, tc.want)
			}
			tok, err := Token()
			if err == nil || tok != "" || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("Token = (%q, %v), want an error with %q", tok, err, tc.want)
			}
			if err != nil && strings.Contains(err.Error(), "ghp_bare") {
				t.Errorf("the error holds what was stored: %v", err)
			}
		})
	}
}

// TestStoredWithoutToken: JSON that names no token holds no credential.
func TestStoredWithoutToken(t *testing.T) {
	t.Setenv("FLAGWIRE_GITHUB_TOKEN", "")
	for _, data := range []string{"{}", "null", `{"github": null}`, `{"github": {}}`, `{"github": {"login": "octo"}}`} {
		dir := t.TempDir()
		t.Setenv("FLAGWIRE_KEYRING", "file")
		t.Setenv("FLAGWIRE_CONFIG_DIR", dir)
		if err := os.WriteFile(filepath.Join(dir, "credentials.json"), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		if c, ok, err := Load(); ok || err != nil {
			t.Errorf("file %s: Load = (%+v, %v, %v), want nothing stored", data, c, ok, err)
		}
	}
	keyring.MockInit()
	t.Cleanup(keyring.MockInit)
	t.Setenv("FLAGWIRE_KEYRING", "")
	if err := keyring.Set("flagwire", "github", `{"login": "octo"}`); err != nil {
		t.Fatal(err)
	}
	if c, ok, err := Load(); ok || err != nil {
		t.Errorf("keychain: Load = (%+v, %v, %v), want nothing stored", c, ok, err)
	}
}

// TestDeleteWithoutConfigDir: with no HOME there is no folder for the file,
// and Delete must not take a credentials.json from the current one.
func TestDeleteWithoutConfigDir(t *testing.T) {
	for _, name := range []string{"FLAGWIRE_CONFIG_DIR", "XDG_CONFIG_HOME", "HOME"} {
		t.Setenv(name, "")
	}
	t.Setenv("FLAGWIRE_KEYRING", "file")
	t.Chdir(t.TempDir())
	if err := os.WriteFile("credentials.json", []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Delete(); err == nil {
		t.Error("Delete without a config directory succeeded, want an error")
	}
	if _, err := os.Stat("credentials.json"); err != nil {
		t.Errorf("./credentials.json is gone: %v", err)
	}
}

func writeCreds(t *testing.T, dir, token string) {
	t.Helper()
	data := []byte(`{"github":{"token":"` + token + `","login":"octo"}}`)
	if err := os.WriteFile(filepath.Join(dir, "credentials.json"), data, 0o600); err != nil {
		t.Fatalf("writing credentials.json: %v", err)
	}
}
