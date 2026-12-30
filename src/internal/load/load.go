// Package load loads a Go module's packages with type information, falling
// back to syntax-only parsing when type-checking is not possible (spec 6.3).
package load

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// File is one Go source file with its syntax tree and, when the package
// type-checked, its type information.
type File struct {
	PkgPath string // import path of the containing package
	RelPath string // module-relative path for reporting
	Fset    *token.FileSet
	File    *ast.File
	Typed   bool // true when Types and Info are usable
	Types   *types.Package
	Info    *types.Info
}

// Module is a loaded Go module.
type Module struct {
	Path       string // module path from go.mod
	Files      []File // sorted by RelPath: scan numbers duplicates in this order
	IllTyped   int    // packages that did not type-check
	SyntaxOnly bool   // true when loading fell back to parsing without types
}

// Load loads every package in the module rooted at dir with full type
// information. When `go list` cannot run at all, it falls back to parsing
// each file on its own (SyntaxOnly).
func Load(dir string) (*Module, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", dir, err)
	}
	modPath, err := modulePath(filepath.Join(absDir, "go.mod"))
	if err != nil {
		return nil, fmt.Errorf("read go.mod: %w", err)
	}
	cfg := &packages.Config{
		Mode:       packages.LoadFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
		Dir:        absDir,
		BuildFlags: []string{"-mod=readonly"},
	}
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		return syntaxLoad(absDir, modPath)
	}
	mod := &Module{Path: modPath}
	for _, p := range pkgs {
		ill := p.Types == nil || p.IllTyped
		if ill {
			mod.IllTyped++
		}
		for i, f := range p.Syntax {
			if f == nil || i >= len(p.CompiledGoFiles) {
				continue
			}
			mod.Files = append(mod.Files, File{
				PkgPath: p.PkgPath,
				RelPath: rel(absDir, p.CompiledGoFiles[i]),
				Fset:    p.Fset,
				File:    f,
				Typed:   !ill && p.TypesInfo != nil,
				Types:   p.Types,
				Info:    p.TypesInfo,
			})
		}
	}
	sortFiles(mod.Files)
	return mod, nil
}

// sortFiles puts files in path order. The go command lists a package after
// the ones it imports, so without this a new import could renumber ids.
func sortFiles(files []File) {
	sort.SliceStable(files, func(i, j int) bool { return files[i].RelPath < files[j].RelPath })
}

// syntaxLoad parses every non-test Go file under dir without type
// information. It is used when `go list` cannot run at all.
func syntaxLoad(dir, modPath string) (*Module, error) {
	fset := token.NewFileSet()
	mod := &Module{Path: modPath, SyntaxOnly: true}
	dirs := map[string]bool{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != dir && (name == "vendor" || name == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return fmt.Errorf("parse %s: %w", rel(dir, path), err)
		}
		dirs[filepath.Dir(path)] = true
		mod.Files = append(mod.Files, File{
			PkgPath: pkgPathFor(modPath, dir, filepath.Dir(path)),
			RelPath: rel(dir, path),
			Fset:    fset,
			File:    f,
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan %s: %w", dir, err)
	}
	mod.IllTyped = len(dirs)
	sortFiles(mod.Files)
	return mod, nil
}

// pkgPathFor guesses the import path of a directory in syntax-only mode.
func pkgPathFor(modPath, root, dir string) string {
	d := rel(root, dir)
	if d == "." {
		return modPath
	}
	return modPath + "/" + d
}

// modulePath reads the module line of a go.mod file.
func modulePath(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "module "); ok {
			p := strings.Trim(strings.TrimSpace(rest), `"`)
			if p != "" {
				return p, nil
			}
		}
	}
	return "", fmt.Errorf("no module line in %s", filepath.Base(path))
}

// rel makes path root-relative for reporting.
func rel(root, path string) string {
	r, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return r
}
