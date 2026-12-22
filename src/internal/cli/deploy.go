package cli

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/config"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/flagd"
)

// deployCommand assembles deploy's command entry (spec 7.8). Its one
// subcommand is `snippet`, which takes a kind: compose or k8s.
func deployCommand() command {
	return command{
		name:        "deploy",
		desc:        "print a deploy snippet (compose or k8s)",
		flags:       deployFlags,
		needsModule: true,
		needsInit:   true,
		run:         runDeploy,
	}
}

// deployFlags registers deploy's flags (spec 7.8).
func deployFlags(fs *flag.FlagSet) {
	registerDir(fs)
	fs.String("app", "", "the app's name (default: app)")
	fs.String("image", "", "the flagd image (default: "+flagd.DefaultFlagdImage+")")
	fs.String("file", "", "the flagd file (default: flagd_file from flagwire.toml)")
}

// splitArgs moves deploy's flags out of args into fs, returning only the
// positional arguments. Go's flag package stops at the first non-flag, so
// without this a flag written after the subcommand or kind is lost (spec
// 7.8 allows it anywhere).
func splitArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	pos := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		a := args[i]
		if len(a) < 2 || a[0] != '-' {
			pos = append(pos, a)
			continue
		}
		name, val, hasVal := strings.Cut(a, "=")
		name = strings.TrimLeft(name, "-")
		l := fs.Lookup(name)
		if l == nil {
			return nil, fmt.Errorf("unknown flag: -%s", name)
		}
		if !hasVal {
			i++
			if i >= len(args) {
				return nil, fmt.Errorf("flag needs an argument: -%s", name)
			}
			val = args[i]
		}
		if err := l.Value.Set(val); err != nil {
			return nil, err
		}
	}
	return pos, nil
}

// runDeploy dispatches deploy's subcommand (spec 7.8). Anything else is a
// usage error (spec 4).
func runDeploy(fs *flag.FlagSet, args []string) int {
	pos, err := splitArgs(fs, args)
	if err != nil {
		return failf(ExitUsage, "%v", err)
	}
	if len(pos) != 2 || pos[0] != "snippet" {
		return failf(ExitUsage, "deploy takes the \"snippet\" subcommand and a kind: compose or k8s")
	}
	kind := pos[1]
	if kind != "compose" && kind != "k8s" {
		return failf(ExitUsage, "deploy snippet takes a kind: compose or k8s")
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
	app := fs.Lookup("app").Value.String()
	if app == "" {
		app = "app"
	}
	image := fs.Lookup("image").Value.String()
	if image == "" {
		image = flagd.DefaultFlagdImage
	}

	if kind == "compose" {
		fmt.Print(flagd.ComposeSnippet(app, image, file))
		return ExitOK
	}
	return runDeployK8s(dir, app, image, file)
}

// runDeployK8s prints the Kubernetes snippet (spec 7.8). It needs the
// flagd file's current content; a missing file fails before printing
// anything, with the same message as toggle.
func runDeployK8s(dir, app, image, file string) int {
	path := flagdPath(dir, file)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return failf(ExitFail, "%s does not exist; run flagwire sync flagd", file)
		}
		return failf(ExitFail, "read %s: %v", file, err)
	}
	fmt.Print(flagd.K8sSnippet(app, image, data))
	return ExitOK
}
