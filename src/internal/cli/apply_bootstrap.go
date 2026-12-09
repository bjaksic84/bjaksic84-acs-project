package cli

import (
	"bytes"
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
	"sort"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/rewrite"
)

// noMainNote is step 5's note when no main package reaches the gated code
// (spec 6.5 step 5).
const noMainNote = "note: no main package imports the gated code; call flags.Setup() at startup"

// applyBootstrap performs step 5 of spec 6.5: every main package of the
// module that has a gated site, or imports one directly or through other
// packages of the module, gets flags.Setup() as the first statement of its
// func main, unless main already calls it. It returns the output lines:
// one `added flags.Setup() to <path>` per main file changed, in path order,
// or the note when no main package reaches the gated code, and the module-
// relative paths of the changed main files, in the same order (the
// `bootstrap` member of apply's --json document).
func applyBootstrap(dir string, b *backup, mod *load.Module, gatedPkgs map[string]bool, flagsPath string, names map[string]string) ([]string, []string, error) {
	var changed []string
	reached := false
	for _, main := range mainsNeedingSetup(mod, gatedPkgs) {
		reached = true
		pkg := pkgOf(mod, main, names)
		for _, rel := range mainFuncFiles(mod, main) {
			path := filepath.Join(dir, rel)
			// Read from disk: step 4 may have gated this very file.
			src, err := os.ReadFile(path)
			if err != nil {
				return nil, nil, fmt.Errorf("read %s: %w", rel, err)
			}
			edited, err := rewrite.BootstrapMain(src, flagsPath, pkg)
			if err != nil {
				return nil, nil, fmt.Errorf("bootstrap %s: %w", rel, err)
			}
			if bytes.Equal(src, edited) {
				continue
			}
			if err := b.record(path); err != nil {
				return nil, nil, err
			}
			mode := b.modes[path]
			if mode == 0 {
				mode = 0o644
			}
			if err := os.WriteFile(path, edited, mode); err != nil {
				return nil, nil, fmt.Errorf("write %s: %w", rel, err)
			}
			changed = append(changed, filepath.ToSlash(rel))
		}
	}
	if !reached {
		return []string{noMainNote}, nil, nil
	}
	sort.Strings(changed)
	lines := make([]string, 0, len(changed))
	for _, rel := range changed {
		lines = append(lines, "added flags.Setup() to "+rel)
	}
	return lines, changed, nil
}

// mainsNeedingSetup returns, in import-path order, the main packages of the
// module that have a gated site or import, directly or through other
// packages of the module, a package with one (spec 6.5 step 5). The import
// graph is the module's own, from internal/load's files; imports from
// outside the module can't lead back into it.
func mainsNeedingSetup(mod *load.Module, gatedPkgs map[string]bool) []string {
	imports := map[string]map[string]bool{}
	isMain := map[string]bool{}
	for _, f := range mod.Files {
		if imports[f.PkgPath] == nil {
			imports[f.PkgPath] = map[string]bool{}
		}
		if f.File.Name.Name == "main" {
			isMain[f.PkgPath] = true
		}
		for _, imp := range f.File.Imports {
			imports[f.PkgPath][importPath(imp)] = true
		}
	}

	// needs reports whether p has a gated site or reaches one; state 1 marks
	// a package being visited, so an import cycle ends the walk.
	state := map[string]int{}
	result := map[string]bool{}
	var needs func(p string) bool
	needs = func(p string) bool {
		if state[p] == 2 {
			return result[p]
		}
		if state[p] == 1 {
			return false
		}
		state[p] = 1
		r := gatedPkgs[p]
		for q := range imports[p] {
			if _, inModule := imports[q]; inModule && needs(q) {
				r = true
			}
		}
		state[p], result[p] = 2, r
		return r
	}

	var mains []string
	for p := range isMain {
		if needs(p) {
			mains = append(mains, p)
		}
	}
	sort.Strings(mains)
	return mains
}

// mainFuncFiles returns the module-relative paths of the files of package
// pkgPath that declare func main, in path order.
func mainFuncFiles(mod *load.Module, pkgPath string) []string {
	var files []string
	for _, f := range mod.Files {
		if f.PkgPath != pkgPath {
			continue
		}
		for _, d := range f.File.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Name.Name == "main" {
				files = append(files, f.RelPath)
				break
			}
		}
	}
	sort.Strings(files)
	return files
}
