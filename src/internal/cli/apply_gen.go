package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gen"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/manifest"
)

// applyConfig is the part of flagwire.toml apply needs (spec 5.1).
type applyConfig struct {
	flagsPackage   string
	envPrefix      string
	ofrep          bool
	verifyCommands []string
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
		} else if v, ok := tomlStringList(line, "commands"); ok {
			// The only `commands` key is [verify]'s (spec 5.1).
			cfg.verifyCommands = v
		}
	}
	return cfg, nil
}

// tomlStringList returns the value of a `key = ["a", "b"]` line of
// flagwire.toml as a []string, unquoted.
func tomlStringList(line, key string) ([]string, bool) {
	prefix := key + " = ["
	if !strings.HasPrefix(line, prefix) {
		return nil, false
	}
	rest := strings.TrimSuffix(strings.TrimPrefix(line, prefix), "]")
	var out []string
	for _, part := range strings.Split(rest, ",") {
		part = strings.TrimSpace(part)
		if len(part) >= 2 && strings.HasPrefix(part, "\"") && strings.HasSuffix(part, "\"") {
			out = append(out, part[1:len(part)-1])
		}
	}
	return out, true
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

// flagsPackageDir resolves flags_package from flagwire.toml, applying the
// init default (spec 5.1): internal/flags when internal/ exists, else flags.
func flagsPackageDir(dir string) (string, error) {
	cfg, err := applyConfigOf(dir)
	if err != nil {
		return "", err
	}
	if cfg.flagsPackage == "" {
		if _, err := os.Stat(filepath.Join(dir, "internal")); err == nil {
			return "internal/flags", nil
		}
		return "flags", nil
	}
	return cfg.flagsPackage, nil
}

// applyGen performs step 3 of spec 6.5: regenerate the flags package at
// flags_package from the manifest as apply leaves it (spec 8). It returns
// the `generated` line, which apply prints after step 4's `gated` lines
// (spec 6.5 Output), and the module-relative paths of the files it wrote,
// in the same order (the `generated` member of apply's --json document).
func applyGen(dir string, b *backup, m *manifest.Manifest) (string, []string, error) {
	cfg, err := applyConfigOf(dir)
	if err != nil {
		return "", nil, err
	}
	flagsDir, err := flagsPackageDir(dir)
	if err != nil {
		return "", nil, err
	}
	if cfg.envPrefix == "" {
		cfg.envPrefix = "FLAG_"
	}

	flags := make([]gen.Flag, 0, len(m.Flags))
	for _, key := range m.Keys() {
		flags = append(flags, gen.Flag{Key: key, Description: m.Description(key)})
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

	pkgDir := filepath.Join(dir, flagsDir)
	if _, err := os.Stat(pkgDir); err != nil && os.IsNotExist(err) {
		// The directory is remembered as created so a rollback removes it
		// (spec 6.6); its files are in created too, and restore skips the
		// ones already gone with the directory.
		if err := b.recordDir(pkgDir); err != nil {
			return "", nil, err
		}
	}
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		return "", nil, fmt.Errorf("create %s: %w", pkgDir, err)
	}
	names := make([]string, 0, len(files))
	var written []string
	for _, f := range files {
		data, err := f.gen()
		if err != nil {
			return "", nil, fmt.Errorf("render %s: %w", f.name, err)
		}
		path := filepath.Join(pkgDir, f.name)
		old, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return "", nil, fmt.Errorf("read %s: %w", path, err)
		}
		// An unchanged file is not remembered, so a rerun of apply that
		// changes nothing leaves an empty backup (spec 6.5 Idempotence),
		// and it is not in the --json document's generated list either.
		if !bytes.Equal(old, data) {
			if err := b.record(path); err != nil {
				return "", nil, err
			}
			if err := os.WriteFile(path, data, 0o644); err != nil {
				return "", nil, fmt.Errorf("write %s: %w", path, err)
			}
			written = append(written, f.name)
		}
		// The `generated` line always names every file of the package.
		names = append(names, f.name)
	}
	// The generated paths are module-relative with slashes, in write order.
	paths := make([]string, 0, len(written))
	for _, name := range written {
		paths = append(paths, filepath.ToSlash(filepath.Join(flagsDir, name)))
	}
	return fmt.Sprintf("generated %s (%s)", flagsDir, strings.Join(names, ", ")), paths, nil
}
