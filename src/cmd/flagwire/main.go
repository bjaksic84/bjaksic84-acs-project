// Command flagwire adds OpenFeature feature flags to Go codebases.
package main

import (
	"os"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:]))
}
