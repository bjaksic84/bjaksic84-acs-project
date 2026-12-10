package rewrite

import "go/ast"

// Pkg is the caller's view of the file being edited's package (PLAN S7d
// note 2): the package's files, and the name an import in one of them
// binds in that file. An import without an explicit name binds the name
// declared by the imported package, which is not always the last element
// of the path (github.com/jessevdk/go-flags is package flags); the AST
// alone cannot give it, so the caller (internal/load) supplies ImportName.
// A zero Pkg is fine: it means no other files are known, and unnamed
// imports fall back to the last element of their path.
type Pkg struct {
	// Files are the package's parsed files, including the file being edited.
	Files []*ast.File
	// ImportName returns the name an import without an explicit name binds
	// in its file, or "" if the caller does not know it.
	ImportName func(f *ast.File, imp *ast.ImportSpec) string
	// Context gives AdoptFile the context 6.5 chooses for a job at byte
	// offset off of the module file rel (a scan.Read's File), from type
	// information for the same bytes: "ctx", "r.Context()", or "" for
	// neither. ok is false when the caller has none for the file; AdoptFile
	// then reads the parameters around the read (load.File.ContextAt).
	Context func(rel string, off int) (c string, ok bool)
}

// importName returns the name imp binds in its file: the explicit name if
// there is one, else ImportName, else the last element of the path.
func (p Pkg) importName(f *ast.File, imp *ast.ImportSpec) string {
	if imp.Name != nil {
		return imp.Name.Name
	}
	if p.ImportName != nil {
		if n := p.ImportName(f, imp); n != "" {
			return n
		}
	}
	return baseName(unquote(imp.Path.Value))
}

// pkgLevelDecl reports whether f declares name at package level: a var,
// const, type or function name.
func pkgLevelDecl(f *ast.File, name string) bool {
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.GenDecl:
			for _, s := range d.Specs {
				switch s := s.(type) {
				case *ast.ValueSpec:
					for _, id := range s.Names {
						if id.Name == name {
							return true
						}
					}
				case *ast.TypeSpec:
					if s.Name.Name == name {
						return true
					}
				}
			}
		case *ast.FuncDecl:
			if d.Name.Name == name {
				return true
			}
		}
	}
	return false
}
