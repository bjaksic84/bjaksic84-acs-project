package cli

import (
	"bytes"
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
	"sort"

	"golang.org/x/tools/go/packages"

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
// gated site.
func applyGate(dir string, b *backup, mod *load.Module, doc *scan.ScanDoc, keys []string, candIDs map[string][]string) (*gateReport, error) {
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

	// The name an unnamed import binds is the declared name of the
	// imported package (PLAN S7d note 2); load them all at once.
	imports := map[string]bool{}
	for _, f := range mod.Files {
		for _, imp := range f.File.Imports {
			imports[importPath(imp)] = true
		}
	}
	paths := make([]string, 0, len(imports))
	for p := range imports {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	declared, err := importNames(dir, paths)
	if err != nil {
		return nil, err
	}
	importName := func(f *ast.File, imp *ast.ImportSpec) string {
		if imp.Name != nil {
			return imp.Name.Name
		}
		return declared[importPath(imp)]
	}

	flagsDir, err := flagsPackageDir(dir)
	if err != nil {
		return nil, err
	}
	flagsPath := mod.Path + "/" + flagsDir

	report := &gateReport{gatedPkgs: map[string]bool{}}
	for _, rel := range files {
		lf, ok := moduleFile(mod, rel)
		if !ok {
			return nil, fmt.Errorf("scan candidate in %s is not a module file", rel)
		}
		report.gatedPkgs[lf.PkgPath] = true
		pkg := rewrite.Pkg{ImportName: importName}
		for _, f := range mod.Files {
			if f.PkgPath == lf.PkgPath {
				pkg.Files = append(pkg.Files, f.File)
			}
		}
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
		unit := "routes"
		if len(sites) == 1 {
			unit = "route"
		}
		report.lines = append(report.lines, fmt.Sprintf("gated %s: %d %s", key, len(sites), unit))
		for _, s := range sites {
			report.lines = append(report.lines, fmt.Sprintf("  %s:%d  %s", s.C.File, s.C.Line, s.C.Pattern))
		}
	}
	return report, nil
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

// importNames maps each import path in paths to the name the imported
// package declares (PLAN S7d note 2): one packages.Load with NeedName over
// the paths. A path that does not load is missing from the map, and the
// caller falls back to the last element of the path (rewrite.Pkg).
func importNames(dir string, paths []string) (map[string]string, error) {
	if len(paths) == 0 {
		return map[string]string{}, nil
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", dir, err)
	}
	cfg := &packages.Config{
		Mode:       packages.NeedName,
		Dir:        abs,
		BuildFlags: []string{"-mod=readonly"},
	}
	pkgs, err := packages.Load(cfg, paths...)
	if err != nil {
		return nil, fmt.Errorf("load import names: %w", err)
	}
	names := map[string]string{}
	for _, p := range pkgs {
		if p.PkgPath != "" && p.Name != "" {
			names[p.PkgPath] = p.Name
		}
	}
	return names, nil
}
