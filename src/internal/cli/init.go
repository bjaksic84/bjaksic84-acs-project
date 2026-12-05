package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// runInit implements `flagwire init` (spec 6.2). It checks everything before
// writing anything: the module must exist (checked by dispatch), flagwire.toml
// must not already be there unless --force is given, and an existing flags.json
// must be a valid manifest.
func runInit(fs *flag.FlagSet, args []string) int {
	dir := fs.Lookup("dir").Value.String()
	force := fs.Lookup("force").Value.String() == "true"

	tomlPath := filepath.Join(dir, "flagwire.toml")
	if _, err := os.Stat(tomlPath); err == nil && !force {
		return failf(ExitFail, "already initialised (flagwire.toml exists); use --force to rewrite it")
	}

	writeManifest := true
	manifestPath := filepath.Join(dir, "flags.json")
	if data, err := os.ReadFile(manifestPath); err == nil {
		if reason := validateManifest(data); reason != "" {
			return failf(ExitFail, "flags.json is not a valid manifest: %s", reason)
		}
		writeManifest = false // keep the existing manifest as it is
	} else if !os.IsNotExist(err) {
		return failf(ExitFail, "cannot read flags.json: %v", err)
	}

	module, err := moduleFromGoMod(filepath.Join(dir, "go.mod"))
	if err != nil {
		return failf(ExitFail, "%v", err)
	}

	flagsPackage := fs.Lookup("flags-package").Value.String()
	if flagsPackage == "" {
		if isDir(filepath.Join(dir, "internal")) {
			flagsPackage = "internal/flags"
		} else {
			flagsPackage = "flags"
		}
	}

	var written []string

	toml := renderTOML(module, flagsPackage)
	if err := os.WriteFile(tomlPath, []byte(toml), 0o644); err != nil {
		return failf(ExitFail, "cannot write flagwire.toml: %v", err)
	}
	written = append(written, "flagwire.toml")

	if writeManifest {
		data, err := emptyManifest()
		if err != nil {
			return failf(ExitFail, "%v", err)
		}
		if err := os.WriteFile(manifestPath, data, 0o644); err != nil {
			return failf(ExitFail, "cannot write flags.json: %v", err)
		}
		written = append(written, "flags.json")
	}

	// Create flagwire's working directory so scan can write scan.json into it
	// (spec 5.3). It is a directory, not a file, so it gets no "wrote" line.
	if err := os.MkdirAll(filepath.Join(dir, ".flagwire"), 0o755); err != nil {
		return failf(ExitFail, "cannot create .flagwire: %v", err)
	}

	added, err := addGitignoreLine(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	} else if added {
		written = append(written, ".gitignore")
	}

	fmt.Printf("initialised flagwire in %s\n", dir)
	for _, name := range written {
		fmt.Printf("  wrote %s\n", name)
	}
	return ExitOK
}

// moduleFromGoMod reads the module path from go.mod (spec 5.1).
func moduleFromGoMod(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("cannot read go.mod: %v", err)
	}
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if !strings.HasPrefix(line, "module ") && !strings.HasPrefix(line, "module\t") {
			continue
		}
		mod := strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "module")), `"`)
		if mod == "" {
			return "", fmt.Errorf("go.mod has no module line")
		}
		return mod, nil
	}
	return "", fmt.Errorf("no module line in go.mod")
}

// renderTOML renders flagwire.toml from the fixed template in spec 5.1,
// substituting only the module path and the flags package.
func renderTOML(module, flagsPackage string) string {
	var b strings.Builder
	b.WriteString("# flagwire configuration. Edit freely; flagwire init --force rewrites it.\n")
	fmt.Fprintf(&b, "module = %q\n", module)
	fmt.Fprintf(&b, "flags_package = %q\n", flagsPackage)
	b.WriteString("manifest = \"flags.json\"\n")
	b.WriteString("providers = [\"env\"]\n")
	b.WriteString("env_prefix = \"FLAG_\"\n")
	b.WriteString("flagd_file = \"flags.flagd.json\"\n")
	b.WriteString("\n[verify]\n")
	b.WriteString("commands = [\"go build ./...\", \"go vet ./...\", \"go test ./...\"]\n")
	b.WriteString("\n# [llm]\n")
	b.WriteString("# base_url = \"http://127.0.0.1:1234/v1\"\n")
	b.WriteString("# model = \"qwen3.8-27b-gsq-rco\"\n")
	return b.String()
}

// emptyManifest renders the initial flags.json (spec 5.2): two-space
// indentation, sorted keys, a final newline. MarshalIndent sorts map keys.
func emptyManifest() ([]byte, error) {
	m := map[string]any{
		"$schema": "https://raw.githubusercontent.com/open-feature/cli/refs/heads/main/schema/v0/flag-manifest.json",
		"flags":   map[string]any{},
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("cannot encode manifest: %v", err)
	}
	return append(data, '\n'), nil
}

// validateManifest reports why data is not a valid manifest (spec 5.2, 6.2):
// it must be JSON with a top-level "flags" object. An empty string means the
// manifest is valid.
func validateManifest(data []byte) string {
	var v struct {
		Flags json.RawMessage `json:"flags"`
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return err.Error()
	}
	if v.Flags == nil {
		return "missing \"flags\" object"
	}
	var obj map[string]any
	if err := json.Unmarshal(v.Flags, &obj); err != nil {
		return "\"flags\" must be an object: " + err.Error()
	}
	return ""
}

// addGitignoreLine ensures .gitignore in dir contains a line ".flagwire/"
// (spec 5.3), creating the file if needed. It reports whether anything was
// written.
func addGitignoreLine(dir string) (bool, error) {
	path := filepath.Join(dir, ".gitignore")
	data, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			return false, fmt.Errorf("cannot read .gitignore: %v", err)
		}
		if err := os.WriteFile(path, []byte(".flagwire/\n"), 0o644); err != nil {
			return false, fmt.Errorf("cannot write .gitignore: %v", err)
		}
		return true, nil
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == ".flagwire/" {
			return false, nil // already there; leave the file alone
		}
	}
	out := data
	if len(out) > 0 && out[len(out)-1] != '\n' {
		out = append(out, '\n')
	}
	out = append(out, []byte(".flagwire/\n")...)
	if err := os.WriteFile(path, out, 0o644); err != nil {
		return false, fmt.Errorf("cannot write .gitignore: %v", err)
	}
	return true, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
