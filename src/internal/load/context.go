package load

import (
	"go/ast"
	"go/types"
)

// ContextAt gives the context spec 6.5 chooses for a job at byte offset off
// of the file, from its type information: "ctx" when the identifier ctx in
// scope there has type context.Context, else "r.Context()" when the r in
// scope is a parameter of type *http.Request, else "". ok is false when the
// file has no usable type information.
func (f File) ContextAt(off int) (c string, ok bool) {
	if !f.Typed || f.Types == nil || f.Fset == nil || f.File == nil {
		return "", false
	}
	tf := f.Fset.File(f.File.Pos())
	if tf == nil || off < 0 || off > tf.Size() {
		return "", false
	}
	pos := tf.Pos(off)
	scope := f.Types.Scope().Innermost(pos)
	if scope == nil {
		return "", false
	}
	if _, obj := scope.LookupParent("ctx", pos); isVarOf(obj, "context", "Context", false) {
		return "ctx", true
	}
	if _, obj := scope.LookupParent("r", pos); isVarOf(obj, "net/http", "Request", true) && f.isParam(obj) {
		return "r.Context()", true
	}
	return "", true
}

// isVarOf reports whether obj is a variable of the named type pkg.name, or a
// pointer to it when ptr is set.
func isVarOf(obj types.Object, pkg, name string, ptr bool) bool {
	v, ok := obj.(*types.Var)
	if !ok {
		return false
	}
	t := types.Unalias(v.Type())
	if ptr {
		p, ok := t.(*types.Pointer)
		if !ok {
			return false
		}
		t = types.Unalias(p.Elem())
	}
	n, ok := t.(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == pkg && n.Obj().Name() == name
}

// isParam reports whether obj is declared as a parameter of a function or a
// function literal in the file.
func (f File) isParam(obj types.Object) bool {
	found := false
	ast.Inspect(f.File, func(n ast.Node) bool {
		if found {
			return false
		}
		if ft, ok := n.(*ast.FuncType); ok && ft.Params != nil {
			for _, field := range ft.Params.List {
				for _, id := range field.Names {
					found = found || id.Pos() == obj.Pos()
				}
			}
		}
		return true
	})
	return found
}
