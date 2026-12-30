package scan

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
)

// varKey identifies a variable for flow tracking: by types.Object when type
// info resolved the identifier, otherwise by name.
type varKey struct {
	name string       // used when no types.Object is available
	obj  types.Object // used when type info resolved the identifier
}

func keyOf(f *load.File, id *ast.Ident) varKey {
	if f.Typed && f.Info != nil {
		if o := f.Info.Defs[id]; o != nil {
			return varKey{obj: o}
		}
		if o := f.Info.Uses[id]; o != nil {
			return varKey{obj: o}
		}
	}
	return varKey{name: id.Name}
}

func (k varKey) equals(o varKey) bool {
	if k.obj != nil || o.obj != nil {
		return k.obj == o.obj && k.obj != nil
	}
	return k.name == o.name
}

// constString resolves e to a constant string, using type info when the file
// is typed and a per-file constant evaluator otherwise (spec 6.3.1).
func constString(f *load.File, e ast.Expr) (string, bool) {
	if f.Typed && f.Info != nil {
		tv, ok := f.Info.Types[e]
		if !ok || tv.Value == nil {
			return "", false
		}
		if tv.Value.Kind() == constant.String {
			return constant.StringVal(tv.Value), true
		}
		return "", false
	}
	return collectSyntaxConsts(f.File).eval(e, map[ast.Expr]bool{})
}

// syntaxConsts evaluates package-level constant expressions without type
// info: string literals, named constants and + chains of them.
type syntaxConsts struct {
	decls map[string]ast.Expr // package-level const name -> value expression
}

func collectSyntaxConsts(f *ast.File) syntaxConsts {
	sc := syntaxConsts{decls: map[string]ast.Expr{}}
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok || len(vs.Names) == 0 || len(vs.Values) == 0 {
				continue
			}
			for i, n := range vs.Names {
				if i < len(vs.Values) {
					sc.decls[n.Name] = vs.Values[i]
				}
			}
		}
	}
	return sc
}

func (sc syntaxConsts) eval(e ast.Expr, seen map[ast.Expr]bool) (string, bool) {
	if e == nil || seen[e] {
		return "", false
	}
	seen[e] = true
	switch v := e.(type) {
	case *ast.BasicLit:
		if v.Kind == token.STRING {
			s, err := strconv.Unquote(v.Value)
			if err != nil {
				return "", false
			}
			return s, true
		}
	case *ast.Ident:
		if d, ok := sc.decls[v.Name]; ok {
			return sc.eval(d, seen)
		}
	case *ast.BinaryExpr:
		if v.Op == token.ADD {
			a, ok1 := sc.eval(v.X, seen)
			b, ok2 := sc.eval(v.Y, seen)
			if ok1 && ok2 {
				return a + b, true
			}
		}
	case *ast.ParenExpr:
		return sc.eval(v.X, seen)
	}
	return "", false
}

// selFunc resolves the function selected by fun: a field or method via
// Selections, or a package-qualified name like os.Getenv via the package's
// scope. It returns nil when fun does not select a function.
func selFunc(f *load.File, fun *ast.SelectorExpr) *types.Func {
	if s, ok := f.Info.Selections[fun]; ok {
		if fn, ok := s.Obj().(*types.Func); ok {
			return fn
		}
	}
	id, ok := fun.X.(*ast.Ident)
	if !ok {
		return nil
	}
	if pn, ok := f.Info.Uses[id].(*types.PkgName); ok {
		if fn, ok := pn.Imported().Scope().Lookup(fun.Sel.Name).(*types.Func); ok {
			return fn
		}
	}
	return nil
}

// boolWords are the constant strings that mark a boolean comparison (rule 1).
var boolWords = map[string]bool{
	"true": true, "TRUE": true, "True": true, "1": true,
	"yes": true, "on": true, "enabled": true, "enable": true,
	"false": true, "FALSE": true, "False": true, "0": true,
	"no": true, "off": true, "disabled": true, "disable": true,
}

// rule4Words are name parts that make an env toggle boolean (rule 4).
var rule4Words = map[string]bool{
	"ENABLE": true, "ENABLED": true, "DISABLE": true, "DISABLED": true,
	"FEATURE": true, "FLAG": true, "FF": true,
}

func isRule4Name(name string) bool {
	for _, part := range strings.Split(name, "_") {
		if rule4Words[part] {
			return true
		}
	}
	return false
}

// fnLabel returns "<pkg>.<Func>" or "<pkg>.<RecvType>.<Method>" for the named
// function containing node; package-level code is "<pkg>.init". Function
// literals belong to their enclosing named function (spec 6.3.4).
func fnLabel(f *load.File, node ast.Node) string {
	pkg := f.File.Name.Name
	for _, decl := range f.File.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		found := false
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if n == node {
				found = true
				return false
			}
			return true
		})
		if !found {
			continue
		}
		label := fd.Name.Name
		if fd.Recv != nil && len(fd.Recv.List) > 0 {
			t := fd.Recv.List[0].Type
			if st, ok := t.(*ast.StarExpr); ok {
				t = st.X
			}
			var recv string
			switch rt := t.(type) {
			case *ast.Ident:
				recv = rt.Name
			case *ast.IndexExpr: // drop type parameters
				if id, ok := rt.X.(*ast.Ident); ok {
					recv = id.Name
				}
			case *ast.IndexListExpr: // several of them
				if id, ok := rt.X.(*ast.Ident); ok {
					recv = id.Name
				}
			}
			if recv != "" {
				label = recv + "." + label
			}
		}
		return pkg + "." + label
	}
	return pkg + ".init"
}

// scopeOf returns the node whose statements contain call: the enclosing
// function body, or the whole file for package-level code.
func scopeOf(f *load.File, call ast.Node) ast.Node {
	for _, decl := range f.File.Decls {
		fd, ok := decl.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		found := false
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			if n == call {
				found = true
				return false
			}
			return true
		})
		if found {
			return fd.Body
		}
	}
	return f.File
}
