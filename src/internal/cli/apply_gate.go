package cli

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"sort"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/rewrite"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// gateReport is what step 4 of spec 6.5 did: the output lines in print
// order, how many files were rewritten, and the packages that now have a
// gated site (step 5 uses them to choose the mains).
type gateReport struct {
	lines     []string
	changed   int
	gatedPkgs map[string]bool
}

// applyGate performs step 4 of spec 6.5: for every key, the candidate ids
// in candIDs[key] are sites; all the sites of one file are gated in one
// rewrite.GateFile call. It returns the `gated` lines (one per key, in key
// order, with one line per site beneath) and the set of packages with a
// gated site. flagsPath is the flags package's import path and names the
// import names internal/load knows (importNames).
func applyGate(dir string, b *backup, mod *load.Module, doc *scan.ScanDoc, keys []string, candIDs map[string][]string, flagsPath string, names map[string]string) (*gateReport, error) {
	byID := map[string]scan.Candidate{}
	for _, c := range doc.Candidates {
		byID[c.ID] = c
	}

	// The sites of every key, in key order.
	sitesByKey := make([][]rewrite.Site, len(keys))
	for i, key := range keys {
		for _, id := range candIDs[key] {
			c, ok := byID[id]
			if !ok {
				return nil, fmt.Errorf("candidate %q is not in the fresh scan", id)
			}
			sitesByKey[i] = append(sitesByKey[i], rewrite.Site{C: c, Key: key})
		}
	}

	// Group the sites per file; every file of the group gets one GateFile
	// call with all its sites, in any order.
	perFile := map[string][]rewrite.Site{}
	for _, sites := range sitesByKey {
		for _, s := range sites {
			perFile[s.C.File] = append(perFile[s.C.File], s)
		}
	}
	files := make([]string, 0, len(perFile))
	for rel := range perFile {
		files = append(files, rel)
	}
	sort.Strings(files)

	report := &gateReport{gatedPkgs: map[string]bool{}}
	for _, rel := range files {
		lf, ok := moduleFile(mod, rel)
		if !ok {
			return nil, fmt.Errorf("scan candidate in %s is not a module file", rel)
		}
		report.gatedPkgs[lf.PkgPath] = true
		pkg := pkgOf(mod, lf.PkgPath, names)
		path := filepath.Join(dir, rel)
		src, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", rel, err)
		}
		edited, err := rewrite.GateFile(src, perFile[rel], flagsPath, pkg)
		if err != nil {
			return nil, fmt.Errorf("gate %s: %w", rel, err)
		}
		if !bytes.Equal(src, edited) {
			if err := b.record(path); err != nil {
				return nil, err
			}
			mode := b.modes[path]
			if mode == 0 {
				mode = 0o644
			}
			if err := os.WriteFile(path, edited, mode); err != nil {
				return nil, fmt.Errorf("write %s: %w", rel, err)
			}
			report.changed++
		}
	}

	// One `gated` line per key, in key order, then one line per site in
	// file-then-line order (spec 6.5 Output).
	for i, key := range keys {
		sites := append([]rewrite.Site{}, sitesByKey[i]...)
		sort.Slice(sites, func(a, b int) bool {
			if sites[a].C.File != sites[b].C.File {
				return sites[a].C.File < sites[b].C.File
			}
			return sites[a].C.Line < sites[b].C.Line
		})
		routes, jobs := 0, 0
		for _, s := range sites {
			if s.C.Kind == "job" {
				jobs++
			} else {
				routes++
			}
		}
		var head string
		switch {
		case routes > 0 && jobs > 0:
			head = fmt.Sprintf("%d route%s, %d job%s", routes, plural(routes), jobs, plural(jobs))
		case routes > 0:
			head = fmt.Sprintf("%d route%s", routes, plural(routes))
		default:
			head = fmt.Sprintf("%d job%s", jobs, plural(jobs))
		}
		report.lines = append(report.lines, "gated "+key+": "+head)
		for _, s := range sites {
			label := s.C.Pattern
			if s.C.Kind == "job" {
				label = s.C.Target
			}
			report.lines = append(report.lines, fmt.Sprintf("  %s:%d  %s", s.C.File, s.C.Line, label))
		}
	}
	return report, nil
}

// plural is "" for one and "s" otherwise, for a count word in a gated line.
func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}

// moduleFile finds the loaded file at module-relative path rel.
func moduleFile(mod *load.Module, rel string) (*load.File, bool) {
	for i := range mod.Files {
		if mod.Files[i].RelPath == rel {
			return &mod.Files[i], true
		}
	}
	return nil, false
}

// importPath is the import path of an import spec, without its quotes.
func importPath(imp *ast.ImportSpec) string {
	p := imp.Path.Value
	return p[1 : len(p)-1]
}

// importNames maps import paths to the name each imported package declares,
// which a bare import binds (PLAN S7d note 2: github.com/jessevdk/go-flags is
// package flags). Both sources are internal/load's: the module's own packages
// by their files' package clause, and every other import by the type
// information of the files that import it. A path neither knows is missing,
// and rewrite.Pkg falls back to the path's last element.
func importNames(mod *load.Module) map[string]string {
	names := map[string]string{}
	for _, f := range mod.Files {
		if f.File.Name.Name != "main" {
			names[f.PkgPath] = f.File.Name.Name
		}
	}
	for _, f := range mod.Files {
		if f.Info == nil {
			continue
		}
		for _, imp := range f.File.Imports {
			p := importPath(imp)
			if _, ok := names[p]; ok {
				continue
			}
			if pn, ok := f.Info.Implicits[imp].(*types.PkgName); ok && pn.Imported() != nil {
				names[p] = pn.Imported().Name()
			}
		}
	}
	return names
}

// pkgOf is the package at pkgPath as rewrite needs it: its files, the name a
// bare import binds there (importNames), and the context a job or an adopted
// read gets at a position, from the loaded file's type information.
func pkgOf(mod *load.Module, pkgPath string, names map[string]string) rewrite.Pkg {
	pkg := rewrite.Pkg{ImportName: func(_ *ast.File, imp *ast.ImportSpec) string {
		return names[importPath(imp)]
	}}
	pkg.Context = func(rel string, off int) (string, bool) {
		for _, f := range mod.Files {
			if f.RelPath == rel {
				return f.ContextAt(off)
			}
		}
		return "", false
	}
	for _, f := range mod.Files {
		if f.PkgPath == pkgPath {
			pkg.Files = append(pkg.Files, f.File)
		}
	}
	return pkg
}
