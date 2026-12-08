package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gen"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/manifest"
)

// applyConfig is the part of flagwire.toml apply needs (spec 5.1).
type applyConfig struct {
	flagsPackage string
	envPrefix    string
	ofrep        bool
}

// applyConfigOf reads flags_package, env_prefix and providers from
// flagwire.toml (spec 5.1). Missing keys keep their init defaults.
func applyConfigOf(dir string) (applyConfig, error) {
	data, err := os.ReadFile(filepath.Join(dir, "flagwire.toml"))
	if err != nil {
		return applyConfig{}, fmt.Errorf("read flagwire.toml: %w", err)
	}
	cfg := applyConfig{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			continue
		}
		if v, ok := tomlValue(line, "flags_package"); ok {
			cfg.flagsPackage = v
		} else if v, ok := tomlValue(line, "env_prefix"); ok {
			cfg.envPrefix = v
		} else if v, ok := tomlValue(line, "providers"); ok && strings.Contains(v, "ofrep") {
			cfg.ofrep = true
		}
	}
	return cfg, nil
}

// tomlValue returns the value of key on a top-level `key = value` line of
// flagwire.toml, unquoted.
func tomlValue(line, key string) (string, bool) {
	prefix := key + " = "
	if !strings.HasPrefix(line, prefix) {
		return "", false
	}
	v := strings.TrimSpace(strings.TrimPrefix(line, prefix))
	if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
		v = v[1 : len(v)-1]
	}
	return v, true
}

// applyGen performs step 3 of spec 6.5: regenerate the flags package at
// flags_package from the manifest as apply leaves it (spec 8) and print the
// `generated` line.
func applyGen(dir string, b *backup, m *manifest.Manifest) error {
	cfg, err := applyConfigOf(dir)
	if err != nil {
		return err
	}
	if cfg.flagsPackage == "" {
		if _, err := os.Stat(filepath.Join(dir, "internal")); err == nil {
			cfg.flagsPackage = "internal/flags"
		} else {
			cfg.flagsPackage = "flags"
		}
	}
	if cfg.envPrefix == "" {
		cfg.envPrefix = "FLAG_"
	}

	flags := make([]gen.Flag, 0, len(m.Flags))
	for _, key := range m.Keys() {
		f, err := m.FlagOf(key)
		if err != nil {
			return err
		}
		flags = append(flags, gen.Flag{Key: key, Description: f.Description})
	}
	files := []struct {
		name string
		gen  func() ([]byte, error)
	}{
		{"flags.go", func() ([]byte, error) { return gen.RenderFlagsGo(flags) }},
		{"setup.go", func() ([]byte, error) { return gen.RenderSetupGo(flags, cfg.envPrefix) }},
	}
	if cfg.ofrep {
		files = append(files, struct {
			name string
			gen  func() ([]byte, error)
		}{"setup_ofrep.go", gen.RenderOFREPGo})
	}

	pkgDir := filepath.Join(dir, cfg.flagsPackage)
	if _, err := os.Stat(pkgDir); err != nil && os.IsNotExist(err) {
		// The directory is remembered as created so a rollback removes it
		// (spec 6.6); its files are in created too, and restore skips the
		// ones already gone with the directory.
		if err := b.recordDir(pkgDir); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", pkgDir, err)
	}
	names := make([]string, 0, len(files))
	for _, f := range files {
		data, err := f.gen()
		if err != nil {
			return fmt.Errorf("render %s: %w", f.name, err)
		}
		path := filepath.Join(pkgDir, f.name)
		if err := b.record(path); err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
		names = append(names, f.name)
	}
	fmt.Printf("generated %s (%s)\n", cfg.flagsPackage, strings.Join(names, ", "))
	return nil
}
