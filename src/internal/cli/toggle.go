package cli

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/config"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/flagd"
)

// toggleCommand assembles toggle's command entry (spec 7.7). It sets one
// flag's defaultVariant in the flagd file and optionally applies the file to
// a Kubernetes ConfigMap.
func toggleCommand() command {
	return command{
		name:        "toggle",
		desc:        "set a flag's defaultVariant in the flagd file",
		flags:       toggleFlags,
		needsModule: true,
		needsInit:   true,
		run:         runToggle,
	}
}

// toggleFlags registers toggle's flags (spec 7.7).
func toggleFlags(fs *flag.FlagSet) {
	registerDir(fs)
	fs.String("file", "", "the flagd file to toggle (default: flagd_file from flagwire.toml)")
	fs.String("k8s-configmap", "", "also apply the file to this ConfigMap")
	fs.String("namespace", "default", "the ConfigMap's namespace (default: default)")
	fs.String("context", "", "the kubectl context to use")
}

// runToggle sets the flag's defaultVariant in the flagd file (spec 7.7),
// rewriting the file in place, then optionally applies it to a ConfigMap.
func runToggle(fs *flag.FlagSet, args []string) int {
	if len(args) != 2 {
		return failf(ExitUsage, "toggle takes a flag key and a value: on or off")
	}
	key, variant := args[0], args[1]
	if variant != "on" && variant != "off" {
		return failf(ExitUsage, "the value must be on or off, got %q", variant)
	}

	dir := fs.Lookup("dir").Value.String()
	cfg, err := config.Load(dir)
	if err != nil {
		return failf(ExitFail, "%v", err)
	}
	if cfg.FlagdFile == "" {
		cfg.FlagdFile = "flags.flagd.json"
	}
	file := fs.Lookup("file").Value.String()
	if file == "" {
		file = cfg.FlagdFile
	}
	path := filepath.Join(dir, file)

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return failf(ExitFail, "%s does not exist; run flagwire sync flagd", file)
		}
		return failf(ExitFail, "read %s: %v", file, err)
	}

	out, err := flagd.Toggle(data, key, variant)
	if err != nil {
		if errors.Is(err, flagd.ErrFlagNotFound) {
			return failf(ExitFail, "flag %q is not in %s; run flagwire sync flagd", key, file)
		}
		return failf(ExitFail, "%s: %v", file, err)
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		return failf(ExitFail, "write %s: %v", file, err)
	}
	fmt.Printf("%s: %s in %s\n", key, variant, file)

	name := fs.Lookup("k8s-configmap").Value.String()
	if name == "" {
		return ExitOK
	}
	ns := fs.Lookup("namespace").Value.String()
	if ns == "" {
		ns = "default"
	}
	ctx := fs.Lookup("context").Value.String()
	if err := applyConfigMap(name, ns, ctx, path); err != nil {
		return failf(ExitFail, "%v", err)
	}
	fmt.Printf("applied configmap %s in namespace %s\n", name, ns)
	return ExitOK
}

// applyConfigMap runs kubectl create configmap NAME --from-file=... --dry-run=client
// -o yaml and pipes its output into kubectl apply -f - (spec 7.7). Either
// failing kubectl fails the toggle with its stderr.
func applyConfigMap(name, ns, ctx, path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve %s: %w", path, err)
	}
	createArgs := k8sArgs(ctx, ns, "create", "configmap", name,
		"--from-file=flags.flagd.json="+abs, "--dry-run=client", "-o", "yaml")
	applyArgs := k8sArgs(ctx, ns, "apply", "-f", "-")

	create := exec.Command("kubectl", createArgs...)
	apply := exec.Command("kubectl", applyArgs...)
	var createErr, applyErr bytes.Buffer
	create.Stderr = &createErr
	apply.Stderr = &applyErr

	pipe, err := create.StdoutPipe()
	if err != nil {
		return fmt.Errorf("pipe kubectl create: %w", err)
	}
	apply.Stdin = pipe

	if err := create.Start(); err != nil {
		return fmt.Errorf("run kubectl create: %w", err)
	}
	if err := apply.Start(); err != nil {
		_ = create.Wait()
		return fmt.Errorf("run kubectl apply: %w", err)
	}
	if err := create.Wait(); err != nil {
		return fmt.Errorf("kubectl create failed: %s", strings.TrimSpace(createErr.String()))
	}
	if err := apply.Wait(); err != nil {
		return fmt.Errorf("kubectl apply failed: %s", strings.TrimSpace(applyErr.String()))
	}
	return nil
}

// k8sArgs builds one kubectl call's arguments (spec 7.7): the context first
// when given, then the namespace, then the verb and its operands.
func k8sArgs(ctx, ns string, rest ...string) []string {
	args := []string{}
	if ctx != "" {
		args = append(args, "--context", ctx)
	}
	args = append(args, "--namespace", ns)
	return append(args, rest...)
}
