package cli

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/config"
)

// The dependencies step 6 adds (spec 6.5).
const (
	goSDKModule = "github.com/open-feature/go-sdk@v1.20.0"
	ofrepModule = "github.com/open-feature/go-sdk-contrib/providers/ofrep@v0.1.7"
)

// defaultVerifyCommands is the init template's [verify] commands (spec 5.1).
var defaultVerifyCommands = []string{"go build ./...", "go vet ./...", "go test ./..."}

// runGo runs `go <args...>` in dir and returns its combined output.
func runGo(dir string, args ...string) (string, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// runCommand runs a verify command in dir (spec 6.6): it is split on
// spaces into a program and its arguments, no shell, and runs with
// flagwire's environment. It returns the command's combined output. An
// empty or blank command is an error, never an index into nothing.
func runCommand(dir, command string) (string, error) {
	args := strings.Fields(command)
	if len(args) == 0 {
		return "", fmt.Errorf("empty verify command")
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// verifyPrecheck loads flagwire.toml and refuses an empty or blank
// verify.commands entry (spec 5.1) before any change. apply and adopt
// both call it before they start changing files.
func verifyPrecheck(dir string) (config.Config, error) {
	cfg, err := config.Load(dir)
	if err != nil {
		return config.Config{}, err
	}
	if cfg.EmptyVerifyEntry() {
		return config.Config{}, fmt.Errorf("verify.commands has an empty entry")
	}
	return cfg, nil
}

// tailLines returns the last n lines of s.
func tailLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

// applyStep6 runs step 6 of spec 6.5: add the OpenFeature Go SDK, and the
// OFREP provider when ofrep is a provider, then `go mod tidy`. On a
// failure apply rolls back and exits 1 (spec 6.5 step 6).
func applyStep6(dir string, ofrep bool) error {
	modules := []string{goSDKModule}
	if ofrep {
		modules = append(modules, ofrepModule)
	}
	for _, module := range modules {
		out, err := runGo(dir, "get", module)
		if err != nil {
			return fmt.Errorf("go get %s failed:\n%s", module, tailLines(out, 30))
		}
	}
	out, err := runGo(dir, "mod", "tidy")
	if err != nil {
		return fmt.Errorf("go mod tidy failed:\n%s", tailLines(out, 30))
	}
	return nil
}

// verifyCommandsOf returns the module's verify.commands, or the init
// default when flagwire.toml gives none (spec 5.1). An explicit
// `commands = []` verifies nothing.
func verifyCommandsOf(cfg config.Config) []string {
	commands, ok := cfg.VerifyCommands()
	if !ok {
		return defaultVerifyCommands
	}
	return commands
}

// applyStep7 runs step 7 of spec 6.5: the verify commands, in order (6.6).
// On the first failure it returns the error `verification failed:
// <command>` plus the last 30 lines of that command's combined output,
// and apply rolls back and exits 3 (6.6). On success it returns the
// exact output line (spec 6.5 Output): `verified:` the commands joined by
// ` && `.
func applyStep7(dir string, commands []string) (string, error) {
	for _, command := range commands {
		out, err := runCommand(dir, command)
		if err != nil {
			return "", fmt.Errorf("verification failed: %s\n%s", command, tailLines(out, 30))
		}
	}
	return "verified: " + strings.Join(commands, " && "), nil
}
