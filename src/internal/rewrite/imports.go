package rewrite

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
)

// flagImportName picks the name the flags package is imported under in f
// (spec 6.5 step 4): the name already used for flagsPath in f, else "flags",
// else "featureflags" if "flags" is taken. A bare import of flagsPath is
// named "flags", because the generated package is always package flags,
// whatever the last element of its path. pkg is f's package, as the caller
// knows it (PLAN S7d note 2).
func flagImportName(f *ast.File, flagsPath string, pkg Pkg) string {
	for _, imp := range f.Imports {
		if unquote(imp.Path.Value) == flagsPath {
			if imp.Name != nil {
				return imp.Name.Name
			}
			return "flags"
		}
	}
	if !nameTaken(f, pkg, "flags") {
		return "flags"
	}
	return "featureflags"
}

// nameTaken reports whether name is taken in the file being edited (f:
// imports, package-level and local declarations) or at package level in
// the rest of the package (PLAN S7d note 2): a package-level declaration in
// another file has package scope, so it takes the name for the whole
// package; an import in another file binds only in that file, so it takes
// nothing from f.
func nameTaken(f *ast.File, pkg Pkg, name string) bool {
	if nameTakenInFile(f, pkg, name) {
		return true
	}
	for _, g := range pkg.Files {
		if g == f {
			continue
		}
		if pkgLevelDecl(g, name) {
			return true
		}
	}
	return false
}

// nameTakenInFile reports whether the package-level name name is taken in f:
// by an import whose effective name is name, or by any declaration of the
// name, at package level or in a function (spec 6.5 step 4, S7c fix 2): a
// local at a gating site or a package-level declaration would shadow or
// collide with the import, so the spliced code must use a different name.
func nameTakenInFile(f *ast.File, pkg Pkg, name string) bool {
	for _, imp := range f.Imports {
		if pkg.importName(f, imp) == name {
			return true
		}
	}
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		switch d := n.(type) {
		case *ast.ValueSpec:
			for _, id := range d.Names {
				if id.Name == name {
					found = true
				}
			}
		case *ast.TypeSpec:
			if d.Name.Name == name {
				found = true
			}
		case *ast.FuncDecl:
			if d.Name.Name == name {
				found = true
			}
			checkFields := func(fl *ast.FieldList) {
				if fl == nil {
					return
				}
				for _, p := range fl.List {
					for _, id := range p.Names {
						if id.Name == name {
							found = true
						}
					}
				}
			}
			checkFields(d.Recv)
			checkFields(d.Type.Params)
			checkFields(d.Type.Results)
		case *ast.AssignStmt:
			for _, l := range d.Lhs {
				if id, ok := l.(*ast.Ident); ok && id.Name == name {
					found = true
				}
			}
		case *ast.RangeStmt:
			checkIdent := func(e ast.Expr) {
				if id, ok := e.(*ast.Ident); ok && id.Name == name {
					found = true
				}
			}
			checkIdent(d.Key)
			checkIdent(d.Value)
		}
		return !found
	})
	return found
}

// hasImport reports whether f already imports path.
func hasImport(f *ast.File, path string) bool {
	for _, imp := range f.Imports {
		if unquote(imp.Path.Value) == path {
			return true
		}
	}
	return false
}

// addFlagsImport splices the flags import into src if it is missing and
// returns the gofmt'ed bytes (spec 9.3: the tree is never printed; the line
// is inserted by position, then go/format).
func addFlagsImport(src []byte, flagsPath, name string) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}
	if !hasImport(f, flagsPath) {
		off, text, err := importInsertion(src, f, fset, name, flagsPath)
		if err != nil {
			return nil, err
		}
		src = append(src[:off], append([]byte(text), src[off:]...)...)
	}
	out, err := format.Source(src)
	if err != nil {
		return nil, fmt.Errorf("gofmt: %w", err)
	}
	return out, nil
}

// importInsertion returns the offset and the text to insert so the file
// imports name "path". Inside a grouped block the line goes in sorted path
// order; otherwise a new single-line import statement is appended after the
// last import declaration. The import is bare only under the name "flags":
// the generated package is always package flags, so a bare import always
// binds "flags" no matter the path's last element; under any other name the
// import carries that name explicitly (spec 6.5 step 4, S7c fix 3).
func importInsertion(src []byte, f *ast.File, fset *token.FileSet, name, path string) (int, string, error) {
	quoted := strconv.Quote(path)
	if name == "flags" {
		name = ""
	}
	specLine := quoted
	if name != "" {
		specLine = name + " " + quoted
	}

	var gd *ast.GenDecl
	for _, d := range f.Decls {
		if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.IMPORT {
			if gd == nil || g.Pos() > gd.Pos() {
				gd = g
			}
		}
	}
	if gd == nil {
		off := lineEnd(src, int(fset.Position(f.Name.End()).Offset))
		return off, "import " + specLine + "\n", nil
	}

	line := func(pos token.Pos) int {
		return lineStart(src, int(fset.Position(pos).Offset))
	}

	if gd.Lparen == token.NoPos {
		off := lineEnd(src, int(fset.Position(gd.End()).Offset))
		return off, "import " + specLine + "\n", nil
	}

	// Grouped: insert inside the parentheses at sorted path position.
	insertAt := line(gd.Rparen)
	for _, s := range gd.Specs {
		imp := s.(*ast.ImportSpec)
		if unquote(imp.Path.Value) > path {
			insertAt = line(imp.Path.Pos())
			break
		}
	}

	indent := ""
	first := line(gd.Specs[0].(*ast.ImportSpec).Path.Pos())
	for i := first; i < len(src) && (src[i] == ' ' || src[i] == '\t'); i++ {
		indent += string(src[i])
	}
	return insertAt, indent + specLine + "\n", nil
}

// lineStart returns the start of the line containing offset off.
func lineStart(src []byte, off int) int {
	s := off
	for s > 0 && src[s-1] != '\n' {
		s--
	}
	return s
}

// lineEnd returns the offset just past the newline ending the line that
// contains offset off (len(src) if there is none).
func lineEnd(src []byte, off int) int {
	e := off
	for e < len(src) && src[e] != '\n' {
		e++
	}
	if e < len(src) {
		e++
	}
	return e
}

// baseName returns the last '/'-separated element of a package path.
func baseName(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

// unquote unwraps a quoted string literal.
func unquote(lit string) string {
	s, err := strconv.Unquote(lit)
	if err != nil {
		return lit
	}
	return s
}
