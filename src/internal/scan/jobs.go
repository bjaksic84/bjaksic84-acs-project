package scan

import (
	"fmt"
	"go/ast"
	"go/types"
	"sort"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
)

// jobCandidates finds every go statement in mod's files (spec 7.1): calls
// of named functions and methods, calls of function values, and anonymous
// go func literals. A file without type information gives no named jobs.
// The results are in file, then line order before ids are assigned, then
// sorted by id in byte order (spec 6.3.4).
func jobCandidates(mod *load.Module, skip func(f load.File) bool) []Candidate {
	var raw []Candidate
	for i := range mod.Files {
		f := &mod.Files[i]
		if isGenerated(f.File) || (skip != nil && skip(*f)) {
			continue
		}
		typed := f.Typed && f.Info != nil
		// Anonymous go statements are numbered per file, per enclosing
		// function name, in source order (spec 7.1, TestJobTargets).
		counts := map[string]int{}
		ast.Inspect(f.File, func(n ast.Node) bool {
			stmt, ok := n.(*ast.GoStmt)
			if !ok {
				return true
			}
			if c := jobCandidateFor(f, stmt, counts, typed); c != nil {
				raw = append(raw, *c)
			}
			return true
		})
	}
	return numberJobs(raw)
}

// jobCandidateFor builds a Candidate for one go statement (spec 7.1).
// HandlerOff and HandlerEnd span the whole go statement; apply wraps it in
// S11b. counts holds, per enclosing function name of the file, how many
// anonymous go statements came before.
func jobCandidateFor(f *load.File, stmt *ast.GoStmt, counts map[string]int, typed bool) *Candidate {
	fn := fnLabel(f, stmt)
	fun := ast.Unparen(stmt.Call.Fun)
	if _, ok := fun.(*ast.FuncLit); !ok && !typed {
		return nil // no named jobs without types
	}
	c := &Candidate{
		Kind:       "job",
		File:       f.RelPath,
		Line:       f.Fset.Position(stmt.Pos()).Line,
		Fn:         fn,
		HandlerOff: int(f.Fset.Position(stmt.Pos()).Offset),
		HandlerEnd: int(f.Fset.Position(stmt.End()).Offset),
	}
	if _, ok := fun.(*ast.FuncLit); ok {
		counts[fn]++
		c.Target = fmt.Sprintf("%s.func%d", fn, counts[fn])
		c.Anonymous = true
		return c
	}
	c.Target = jobTarget(f, stmt.Call.Fun)
	return c
}

// jobTarget names the called function in the func format of 6.3:
// <pkg>.<Func> or <pkg>.<Type>.<Method> from the *types.Func and its
// receiver's type without the pointer. An interface's method has the
// interface's name. A call that is not of a named function or method —
// a function value, a builtin — is the callee's go/types.ExprString
// (spec 7.1, Q34), and so is the predeclared error's method, which has no
// package. A run.Of[int] callee is the name around its types.
func jobTarget(f *load.File, fun ast.Expr) string {
	un := ast.Unparen(fun)
	switch v := un.(type) {
	case *ast.IndexExpr:
		un = ast.Unparen(v.X)
	case *ast.IndexListExpr:
		un = ast.Unparen(v.X)
	}
	var fn *types.Func
	switch v := un.(type) {
	case *ast.SelectorExpr:
		fn = selFunc(f, v)
	case *ast.Ident:
		if u, ok := f.Info.Uses[v].(*types.Func); ok {
			fn = u
		}
	}
	if fn == nil || fn.Pkg() == nil {
		return types.ExprString(fun)
	}
	pkg := fn.Pkg().Name()
	sig := fn.Type().(*types.Signature)
	rcv := sig.Recv()
	if rcv == nil {
		return pkg + "." + fn.Name()
	}
	t := types.Unalias(rcv.Type())
	if p, ok := t.(*types.Pointer); ok {
		t = types.Unalias(p.Elem())
	}
	// A named interface is a *types.Named, so a method of an interface has
	// the interface's name (spec 7.1).
	if tn, ok := t.(*types.Named); ok {
		return pkg + "." + tn.Obj().Name() + "." + fn.Name()
	}
	return types.ExprString(fun)
}

// numberJobs assigns ids: "job:" + target, with #2, #3, ... for a target
// started more than once, in the file, then line order of the walk
// (spec 7.1). The result is sorted by id in byte order (spec 6.3.4).
func numberJobs(raw []Candidate) []Candidate {
	counts := map[string]int{}
	out := make([]Candidate, len(raw))
	for i, c := range raw {
		counts[c.Target]++
		id := "job:" + c.Target
		if counts[c.Target] > 1 {
			id += "#" + fmt.Sprint(counts[c.Target])
		}
		c.ID = id
		out[i] = c
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}
