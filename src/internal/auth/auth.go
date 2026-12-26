// Package auth stores and resolves the GitHub token flagwire uses (spec 7.4).
package auth

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/zalando/go-keyring"
)

// keyringService and keyringAccount name flagwire's stored credential in
// the OS keychain (spec 7.4).
const (
	keyringService = "flagwire"
	keyringAccount = "github"
)

// Cred is the stored GitHub credential.
type Cred struct {
	Token string `json:"token"`
	Login string `json:"login"`
}

// fileCreds is the on-disk shape of credentials.json (spec 7.4).
type fileCreds struct {
	GitHub Cred `json:"github"`
}

// Load reads the stored credential. The bool reports whether one is stored:
// JSON without a token, such as {}, holds none. An error means storage exists but cannot be read: spec 7.4 requires exit 1
// with the reason for auth and pr, never "not logged in".
func Load() (Cred, bool, error) {
	if os.Getenv("FLAGWIRE_KEYRING") == "file" {
		return loadFile()
	}
	val, err := keyring.Get(keyringService, keyringAccount)
	if err != nil {
		if errors.Is(err, keyring.ErrNotFound) {
			return Cred{}, false, nil
		}
		return Cred{}, false, err
	}
	var c Cred
	if err := json.Unmarshal([]byte(val), &c); err != nil {
		return Cred{}, false, errors.New("stored credential is not JSON")
	}
	return c, c.Token != "", nil
}

// Save stores the credential in the keychain, or in credentials.json when
// FLAGWIRE_KEYRING=file (spec 7.4).
func Save(c Cred) error {
	if os.Getenv("FLAGWIRE_KEYRING") == "file" {
		return saveFile(c)
	}
	val, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return keyring.Set(keyringService, keyringAccount, string(val))
}

// Delete removes the stored credential; deleting nothing is not an error
// (spec 7.4: logout exits 0 even when none is stored).
func Delete() error {
	if os.Getenv("FLAGWIRE_KEYRING") == "file" {
		dir := configDir()
		if dir == "" { // never ./credentials.json, which isn't flagwire's
			return errors.New("no config directory")
		}
		err := os.Remove(filepath.Join(dir, "credentials.json"))
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	err := keyring.Delete(keyringService, keyringAccount)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return err
	}
	return nil
}

// Token returns the GitHub token to use: FLAGWIRE_GITHUB_TOKEN when set,
// else the stored credential's token. An error means storage cannot be
// read (spec 7.4). An empty token with a nil error means nothing is stored
// and no env token is set.
func Token() (string, error) {
	if tok := os.Getenv("FLAGWIRE_GITHUB_TOKEN"); tok != "" {
		return tok, nil
	}
	c, ok, err := Load()
	if err != nil {
		return "", err
	}
	if !ok {
		return "", nil
	}
	return c.Token, nil
}

// configDir returns FLAGWIRE_CONFIG_DIR when set, else the flagwire folder
// under os.UserConfigDir() (spec 7.4). Empty when neither is available.
func configDir() string {
	if env := os.Getenv("FLAGWIRE_CONFIG_DIR"); env != "" {
		return env
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "flagwire")
}

func loadFile() (Cred, bool, error) {
	dir := configDir()
	if dir == "" {
		return Cred{}, false, errors.New("no config directory")
	}
	data, err := os.ReadFile(filepath.Join(dir, "credentials.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return Cred{}, false, nil
		}
		return Cred{}, false, err
	}
	var fc fileCreds
	if err := json.Unmarshal(data, &fc); err != nil {
		return Cred{}, false, errors.New("credentials.json is not JSON")
	}
	return fc.GitHub, fc.GitHub.Token != "", nil
}

func saveFile(c Cred) error {
	dir := configDir()
	if dir == "" {
		return errors.New("no config directory")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(fileCreds{GitHub: c})
	if err != nil {
		return err
	}
	p := filepath.Join(dir, "credentials.json")
	if err := os.WriteFile(p, data, 0o600); err != nil {
		return err
	}
	// os.WriteFile keeps the mode of an existing file; spec 7.4 wants 0600.
	return os.Chmod(p, 0o600)
}
