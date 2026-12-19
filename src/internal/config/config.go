// Package config reads and parses the module's flagwire.toml (spec 5.1).
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Config is flagwire.toml (spec 5.1). A missing file is a zero Config.
type Config struct {
	Module       string   `toml:"module"`
	FlagsPackage string   `toml:"flags_package"`
	Manifest     string   `toml:"manifest"`
	Providers    []string `toml:"providers"`
	EnvPrefix    string   `toml:"env_prefix"`
	FlagdFile    string   `toml:"flagd_file"`
	Verify       Verify   `toml:"verify"`
	LLM          *LLM     `toml:"llm"`
}

// Verify is the [verify] table (spec 5.1).
type Verify struct {
	// Commands is nil when the file has no [verify] commands key. An
	// explicit `commands = []` decodes to a non-nil empty slice: it
	// verifies nothing (spec 5.1).
	Commands *[]string `toml:"commands"`
}

// LLM is the [llm] table (spec 5.1). It is commented out by init, so it is
// nil in a fresh file. The API key is never stored in the file.
type LLM struct {
	BaseURL string `toml:"base_url"`
	Model   string `toml:"model"`
}

// Load reads and parses dir's flagwire.toml. A missing file is a zero
// Config, not an error; the caller applies the spec 5.1 defaults.
func Load(dir string) (Config, error) {
	data, err := os.ReadFile(filepath.Join(dir, "flagwire.toml"))
	if err != nil {
		if os.IsNotExist(err) {
			return Config{}, nil
		}
		return Config{}, fmt.Errorf("read flagwire.toml: %w", err)
	}
	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		// Spec 5.1: the caller prints the message as `flagwire:
		// flagwire.toml: <the parser's message>`.
		return Config{}, fmt.Errorf("flagwire.toml: %w", err)
	}
	return cfg, nil
}

// VerifyCommands returns the file's [verify] commands and whether the file
// gave any at all (spec 5.1): without [verify] or its commands the
// template's three run (ok is false); an explicit `commands = []` verifies
// nothing (ok is true, an empty list).
func (c Config) VerifyCommands() ([]string, bool) {
	if c.Verify.Commands == nil {
		return nil, false
	}
	return *c.Verify.Commands, true
}

// EmptyVerifyEntry reports whether any of the file's [verify] commands is
// empty or blank (spec 5.1); such a file is refused before any change.
func (c Config) EmptyVerifyEntry() bool {
	commands, ok := c.VerifyCommands()
	if !ok {
		return false
	}
	for _, command := range commands {
		if strings.TrimSpace(command) == "" {
			return true
		}
	}
	return false
}

// OFREP reports whether ofrep is one of the file's providers (spec 5.1).
func (c Config) OFREP() bool {
	for _, p := range c.Providers {
		if p == "ofrep" {
			return true
		}
	}
	return false
}

// ModelConfigured reports whether a model is configured (spec 5.1): the
// [llm] table is present in the file, or FLAGWIRE_LLM_BASE_URL is set.
func (c Config) ModelConfigured() bool {
	return os.Getenv("FLAGWIRE_LLM_BASE_URL") != "" || c.LLM != nil
}
