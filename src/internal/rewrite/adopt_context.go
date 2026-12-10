package rewrite

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
)

// context returns C for a read (spec 6.5, jobs): ctx when an identifier ctx
// of type context.Context is in scope there, else r.Context() when a
// parameter r of type *http.Request is, else context.Background() under the
// file's name for the context import (one is added when there is none). The
// caller's type information decides when Pkg.Context has it; otherwise the
// parameters of the functions around the read do, innermost first.
func (a *adopter) context(r AdoptRead, rc readCall) string {
	c, known := "", false
	if a.pkg.Context != nil {
		c, known = a.pkg.Context(r.Read.File, a.fset.Position(rc.call.Pos()).Offset)
	}
	if !known {
		c = contextFromParams(rc.path, importedAs(a.f, "context"), importedAs(a.f, "net/http"))
	}
	if c != "" {
		return c
	}
	name := importedAs(a.f, "context")
	if name == "" {
		name = "context"
		a.needContext = true
	}
	return name + ".Background()"
}

// contextFromParams chooses C from the parameters of the functions around a
// read, innermost first: the innermost parameter named ctx decides whether
// ctx is a context.Context, and likewise r for *http.Request. ctxPkg and
// httpPkg are the file's names for those imports ("" when not imported).
func contextFromParams(path []ast.Node, ctxPkg, httpPkg string) string {
	var ctx, r *bool
	for i := len(path) - 1; i >= 0; i-- {
		var ft *ast.FuncType
		switch n := path[i].(type) {
		case *ast.FuncLit:
			ft = n.Type
		case *ast.FuncDecl:
			ft = n.Type
		}
		if ft == nil || ft.Params == nil {
			continue
		}
		for _, field := range ft.Params.List {
			for _, id := range field.Names {
				if id.Name == "ctx" && ctx == nil {
					ok := ctxPkg != "" && isSel(field.Type, ctxPkg, "Context")
					ctx = &ok
				}
				if id.Name == "r" && r == nil {
					star, isStar := field.Type.(*ast.StarExpr)
					ok := httpPkg != "" && isStar && isSel(star.X, httpPkg, "Request")
					r = &ok
				}
			}
		}
	}
	switch {
	case ctx != nil && *ctx:
		return "ctx"
	case r != nil && *r:
		return "r.Context()"
	}
	return ""
}

// importedAs returns the name f's import of path binds, or "" when f doesn't
// import it under a name code can use (not at all, or as _ or .).
func importedAs(f *ast.File, path string) string {
	for _, imp := range f.Imports {
		if unquote(imp.Path.Value) != path {
			continue
		}
		if imp.Name == nil {
			return baseName(path)
		}
		if imp.Name.Name != "_" && imp.Name.Name != "." {
			return imp.Name.Name
		}
	}
	return ""
}

// addImport splices a bare import of path into src unless src already
// imports it under a usable name, and returns the gofmt'ed bytes (9.3).
func addImport(src []byte, path string) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}
	if importedAs(f, path) != "" {
		return src, nil
	}
	off, text, err := importInsertion(src, f, fset, "", path)
	if err != nil {
		return nil, err
	}
	out, err := format.Source(append(src[:off:off], append([]byte(text), src[off:]...)...))
	if err != nil {
		return nil, fmt.Errorf("gofmt: %w", err)
	}
	return out, nil
}
