// Package auth resolves the GitHub token flagwire uses (spec 7.4).
package auth

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Token returns the GitHub token to use: FLAGWIRE_GITHUB_TOKEN when set,
// else the stored credential when FLAGWIRE_KEYRING=file, else "".
func Token() string {
	if tok := os.Getenv("FLAGWIRE_GITHUB_TOKEN"); tok != "" {
		return tok
	}
	if os.Getenv("FLAGWIRE_KEYRING") != "file" {
		return ""
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	if env := os.Getenv("FLAGWIRE_CONFIG_DIR"); env != "" {
		dir = env
	}
	data, err := os.ReadFile(filepath.Join(dir, "credentials.json"))
	if err != nil {
		return ""
	}
	var creds struct {
		GitHub struct {
			Token string `json:"token"`
		} `json:"github"`
	}
	if err := json.Unmarshal(data, &creds); err != nil {
		return ""
	}
	return creds.GitHub.Token
}
