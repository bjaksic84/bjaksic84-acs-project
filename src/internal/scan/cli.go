package scan

import (
	"go/ast"
	"go/types"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
)

// findFlagReads returns every boolean command-line flag registration in the
// file: flag.Bool, flag.BoolVar and FlagSet.Bool / FlagSet.BoolVar (spec 6.3).
func findFlagReads(f *load.File) []fileRead {
	var out []fileRead
	ast.Inspect(f.File, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if name, via, ok := flagCall(f, call); ok && name != "" {
			out = append(out, fileRead{name: name, via: via, call: call})
		}
		return true
	})
	return out
}

// flagCall reports whether call registers a boolean flag and returns the
// flag's name argument.
func flagCall(f *load.File, call *ast.CallExpr) (name, via string, ok bool) {
	sel, isSel := call.Fun.(*ast.SelectorExpr)
	if !isSel {
		return "", "", false
	}
	var method string // "Bool" or "BoolVar"; "" when not a flag call
	var pkgPath string
	switch {
	case f.Typed && f.Info != nil:
		fn := selFunc(f, sel)
		if fn == nil || fn.Pkg() == nil {
			return "", "", false
		}
		pkgPath = fn.Pkg().Path()
		method = fn.Name()
	default: // syntax fallback: match on names only
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Name != "flag" {
			return "", "", false
		}
		pkgPath = "flag"
		method = sel.Sel.Name
	}
	if method != "Bool" && method != "BoolVar" {
		return "", "", false
	}
	var argIdx int
	switch {
	case isFlagSetMethod(f, sel):
		via = "FlagSet." + method
	default:
		if pkgPath != "flag" {
			return "", "", false
		}
		via = "flag." + method
	}
	argIdx = 0
	if method == "BoolVar" {
		argIdx = 1
	}
	if len(call.Args) <= argIdx {
		return "", "", false
	}
	name, ok = constString(f, call.Args[argIdx])
	if !ok {
		return "", "", false
	}
	return name, via, true
}

// isFlagSetMethod reports whether the selection is a method of *flag.FlagSet.
func isFlagSetMethod(f *load.File, sel *ast.SelectorExpr) bool {
	if !f.Typed || f.Info == nil {
		return false
	}
	s, ok := f.Info.Selections[sel]
	if !ok {
		return false
	}
	fn, ok := s.Obj().(*types.Func)
	if !ok {
		return false
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() == nil {
		return false
	}
	t := sig.Recv().Type()
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Name() == "FlagSet" && obj.Pkg() != nil && obj.Pkg().Path() == "flag"
}

// flagToggles returns the command-line flag toggles in mod's files. Every
// boolean flag is a boolean toggle (spec 6.3).
func flagToggles(mod *load.Module, skip func(f load.File) bool) []Toggle {
	byID := map[string]*Toggle{}
	for i := range mod.Files {
		f := &mod.Files[i]
		if isGenerated(f.File) || (skip != nil && skip(*f)) {
			continue
		}
		for _, r := range findFlagReads(f) {
			id := "flag:" + r.name
			t := byID[id]
			if t == nil {
				t = &Toggle{ID: id, Kind: "cli-flag", Name: r.name, Boolean: true}
				byID[id] = t
			}
			addVia(t, r.via)
			t.Reads = append(t.Reads, Read{
				File: f.RelPath,
				Line: f.Fset.Position(r.call.Pos()).Line,
				Fn:   fnLabel(f, r.call),
				Via:  r.via,
			})
		}
	}
	return finishToggles(byID)
}
