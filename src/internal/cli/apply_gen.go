package cli

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/config"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gen"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/manifest"
)

// flagsPackageDir resolves flags_package from flagwire.toml, applying the
// init default (spec 5.1): internal/flags when internal/ exists, else flags.
func flagsPackageDir(dir string) (string, error) {
	cfg, err := config.Load(dir)
	if err != nil {
		return "", err
	}
	if cfg.FlagsPackage == "" {
		if _, err := os.Stat(filepath.Join(dir, "internal")); err == nil {
			return "internal/flags", nil
		}
		return "flags", nil
	}
	return cfg.FlagsPackage, nil
}

// applyGen performs step 3 of spec 6.5: regenerate the flags package at
// flags_package from the manifest as apply leaves it (spec 8). It returns
// the `generated` line, which apply prints after step 4's `gated` lines
// (spec 6.5 Output), and the module-relative paths of the files it wrote,
// in the same order (the `generated` member of apply's --json document).
func applyGen(dir string, b *backup, m *manifest.Manifest) (string, []string, error) {
	cfg, err := config.Load(dir)
	if err != nil {
		return "", nil, err
	}
	flagsDir, err := flagsPackageDir(dir)
	if err != nil {
		return "", nil, err
	}
	if cfg.EnvPrefix == "" {
		cfg.EnvPrefix = "FLAG_"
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
		{"setup.go", func() ([]byte, error) { return gen.RenderSetupGo(flags, cfg.EnvPrefix) }},
	}
	if cfg.OFREP() {
		files = append(files, struct {
			name string
			gen  func() ([]byte, error)
		}{"setup_ofrep.go", gen.RenderOFREPGo})
	}

	pkgDir := filepath.Join(dir, flagsDir)
	// The outermost directory MkdirAll will create (pkgDir itself, or a
	// parent of a nested flags_package) is remembered as created so a
	// rollback removes it and all under it (spec 6.6); its files are in
	// created too, and restore skips the ones already gone with it.
	created, err := firstMissingDir(dir, pkgDir)
	if err != nil {
		return "", nil, err
	}
	if created != "" {
		if err := b.recordDir(created); err != nil {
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
