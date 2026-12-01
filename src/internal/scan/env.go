package scan

import (
	"go/ast"
	"go/types"
	"regexp"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
)

var envNameRE = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)

// fileRead is one toggle read found in a file.
type fileRead struct {
	name string
	via  string
	call *ast.CallExpr
}

// findEnvReads returns every environment-variable read in the file: direct
// os.Getenv / os.LookupEnv calls and calls through variables of function
// type (spec 6.3).
func findEnvReads(f *load.File) []fileRead {
	var out []fileRead
	ast.Inspect(f.File, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if name, via, ok := envCall(f, call); ok && envNameRE.MatchString(name) {
			out = append(out, fileRead{name: name, via: via, call: call})
		}
		return true
	})
	return out
}

// envCall reports whether call reads an environment variable and how.
func envCall(f *load.File, call *ast.CallExpr) (name, via string, ok bool) {
	if len(call.Args) != 1 {
		return "", "", false
	}
	name, ok = constString(f, call.Args[0])
	if !ok {
		return "", "", false
	}
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		if f.Typed && f.Info != nil {
			if s, ok := f.Info.Selections[fun]; ok {
				if v, ok := s.Obj().(*types.Var); ok && isLookupType(v.Type()) {
					return name, fun.Sel.Name, true // struct field of function type
				}
			}
			fn := selFunc(f, fun)
			if fn == nil || fn.Pkg() == nil {
				return "", "", false
			}
			switch {
			case fn.Pkg().Path() == "os" && (fn.Name() == "Getenv" || fn.Name() == "LookupEnv"):
				return name, "os." + fn.Name(), true
			case fn.Pkg().Path() == "strconv" && fn.Name() == "ParseBool":
				// not a read; handled by the boolean rules
				return "", "", false
			}
			return "", "", false
		}
		if id, ok := fun.X.(*ast.Ident); ok && id.Name == "os" {
			if fun.Sel.Name == "Getenv" || fun.Sel.Name == "LookupEnv" {
				return name, "os." + fun.Sel.Name, true
			}
		}
	case *ast.Ident:
		if f.Typed && f.Info != nil {
			if v, ok := f.Info.Uses[fun].(*types.Var); ok && isLookupType(v.Type()) {
				return name, fun.Name, true
			}
		}
	}
	return "", "", false
}

// isLookupType reports whether t is func(string) string or
// func(string) (string, bool).
func isLookupType(t types.Type) bool {
	sig, ok := t.Underlying().(*types.Signature)
	if !ok || sig.Params().Len() != 1 || !isString(sig.Params().At(0).Type()) {
		return false
	}
	switch sig.Results().Len() {
	case 1:
		return isString(sig.Results().At(0).Type())
	case 2:
		return isString(sig.Results().At(0).Type()) && isBool(sig.Results().At(1).Type())
	}
	return false
}

func isString(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Kind() == types.String
}

func isBool(t types.Type) bool {
	b, ok := t.Underlying().(*types.Basic)
	return ok && b.Kind() == types.Bool
}
