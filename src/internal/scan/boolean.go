package scan

import (
	"go/ast"
	"go/token"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
)

// envIsBoolean applies the four boolean rules of spec 6.3 to one read.
func envIsBoolean(f *load.File, r fileRead) bool {
	if isRule4Name(r.name) {
		return true // rule 4
	}
	scope := scopeOf(f, r.call)
	if comparedWithWord(f, scope, r.call) || passedToParseBool(f, scope, r.call) {
		return true // rules 1 and 2
	}
	for _, k := range assignedVars(scope, f, r.call) {
		if varComparedWithWord(f, scope, k) || varPassedToParseBool(f, scope, k) {
			return true // rule 3
		}
	}
	return false
}

// comparedWithWord reports whether expr is == or != a boolean word constant.
func comparedWithWord(f *load.File, scope ast.Node, expr ast.Expr) bool {
	found := false
	ast.Inspect(scope, func(n ast.Node) bool {
		be, ok := n.(*ast.BinaryExpr)
		if !ok || (be.Op != token.EQL && be.Op != token.NEQ) {
			return true
		}
		var other ast.Expr
		switch {
		case be.X == expr:
			other = be.Y
		case be.Y == expr:
			other = be.X
		default:
			return true
		}
		if s, ok := constString(f, other); ok && boolWords[s] {
			found = true
			return false
		}
		return true
	})
	return found
}

// passedToParseBool reports whether expr is the argument of strconv.ParseBool.
func passedToParseBool(f *load.File, scope ast.Node, expr ast.Expr) bool {
	found := false
	ast.Inspect(scope, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 || call.Args[0] != expr || !isParseBool(f, call.Fun) {
			return true
		}
		found = true
		return false
	})
	return found
}

func isParseBool(f *load.File, fun ast.Expr) bool {
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	if f.Typed && f.Info != nil {
		fn := selFunc(f, sel)
		return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == "strconv" && fn.Name() == "ParseBool"
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == "strconv" && sel.Sel.Name == "ParseBool"
}

// assignedVars returns the variables assigned from call in scope (rule 3).
func assignedVars(scope ast.Node, f *load.File, call *ast.CallExpr) []varKey {
	var keys []varKey
	ast.Inspect(scope, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || (as.Tok != token.ASSIGN && as.Tok != token.DEFINE) {
			return true
		}
		contains := false
		for _, rhs := range as.Rhs {
			ast.Inspect(rhs, func(m ast.Node) bool {
				if m == call {
					contains = true
					return false
				}
				return true
			})
			if contains {
				break
			}
		}
		if !contains {
			return true
		}
		for _, lhs := range as.Lhs {
			if id, ok := lhs.(*ast.Ident); ok {
				keys = append(keys, keyOf(f, id))
			}
		}
		return true
	})
	return keys
}

// varComparedWithWord reports whether variable k is == or != a word constant.
func varComparedWithWord(f *load.File, scope ast.Node, k varKey) bool {
	found := false
	ast.Inspect(scope, func(n ast.Node) bool {
		be, ok := n.(*ast.BinaryExpr)
		if !ok || (be.Op != token.EQL && be.Op != token.NEQ) {
			return true
		}
		var other ast.Expr
		switch {
		case isIdentKey(f, be.X, k):
			other = be.Y
		case isIdentKey(f, be.Y, k):
			other = be.X
		default:
			return true
		}
		if s, ok := constString(f, other); ok && boolWords[s] {
			found = true
			return false
		}
		return true
	})
	return found
}

func isIdentKey(f *load.File, e ast.Expr, k varKey) bool {
	id, ok := e.(*ast.Ident)
	return ok && keyOf(f, id).equals(k)
}

// varPassedToParseBool reports whether variable k is parsed with ParseBool.
func varPassedToParseBool(f *load.File, scope ast.Node, k varKey) bool {
	found := false
	ast.Inspect(scope, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 || !isParseBool(f, call.Fun) {
			return true
		}
		if isIdentKey(f, call.Args[0], k) {
			found = true
			return false
		}
		return true
	})
	return found
}
