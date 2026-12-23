package cli

import (
	"flag"
	"fmt"
	"os"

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

// runDeploy dispatches deploy's subcommand (spec 7.8). Run has already
// parsed the flags with splitFlags, so args holds only the positional
// arguments. Anything else is a usage error (spec 4).
func runDeploy(fs *flag.FlagSet, args []string) int {
	if len(args) != 2 || args[0] != "snippet" {
		return failf(ExitUsage, "deploy takes the \"snippet\" subcommand and a kind: compose or k8s")
	}
	kind := args[1]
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
