// Package scan reports feature-flag findings in a Go module. In S3 it finds
// route candidates: ServeMux and net/http registrations, wrapper registrars
// and route tables (spec 6.3.2).
package scan

import (
	"fmt"
	"go/ast"
	"go/types"
	"regexp"
	"sort"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
)

// patternRe is the shape of a route pattern (spec 6.3.2).
var patternRe = regexp.MustCompile(`^((GET|HEAD|POST|PUT|PATCH|DELETE|OPTIONS|CONNECT|TRACE) )?/\S*$`)

// methodRe extracts the optional method prefix of a route pattern.
var methodRe = regexp.MustCompile(`^(GET|HEAD|POST|PUT|PATCH|DELETE|OPTIONS|CONNECT|TRACE) \S+$`)

// generatedRe matches the first comment line of a generated file (spec 6.3).
// CommentGroup.Text strips the "//" markers, so match without them.
var generatedRe = regexp.MustCompile(`^Code generated .* DO NOT EDIT\.$`)

// routeCandidates finds every route registration in mod's files (spec 6.3.2):
// (*http.ServeMux).HandleFunc/Handle, http.HandleFunc/Handle, registrar calls
// and route-table entries. The pattern must be a constant string shaped as the
// spec requires. skip may drop whole packages. Results are in file, then line
// order before ids are assigned, then sorted by id in byte order (spec 6.3.4).
func routeCandidates(mod *load.Module, skip func(f load.File) bool) []Candidate {
	var raw []Candidate
	for i := range mod.Files {
		f := &mod.Files[i]
		if isGenerated(f.File) || (skip != nil && skip(*f)) {
			continue
		}
		if f.Typed && f.Info != nil {
			findTypedRoutes(f, mod.Path, &raw)
		} else {
			findSyntaxRoutes(f, &raw)
		}
	}
	return numberCandidates(raw)
}

// numberCandidates assigns ids: "route:" + pattern, with #2, #3, ... for
// duplicates in the (already established) file, then line order (spec 6.3.2).
// The result is sorted by id in byte order (spec 6.3.4).
func numberCandidates(raw []Candidate) []Candidate {
	counts := map[string]int{}
	out := make([]Candidate, len(raw))
	for i, c := range raw {
		counts[c.Pattern]++
		id := "route:" + c.Pattern
		if counts[c.Pattern] > 1 {
			id += "#" + fmt.Sprint(counts[c.Pattern])
		}
		c.ID = id
		out[i] = c
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// candidateFor builds a Candidate from a constant pattern and its handler
// argument expression, at node (a call or a table entry). The line is the
// line of the call, or of the entry's opening brace (spec 6.3.2). takesFunc
// reports that the handler is a function, not an http.Handler (S7b).
func candidateFor(f *load.File, pattern string, handler ast.Expr, via string, node ast.Node, takesFunc bool) Candidate {
	method, path := "", pattern
	if m := methodRe.FindStringSubmatch(pattern); m != nil {
		method = m[1]
		path = pattern[len(m[1])+1:]
	}
	h := ""
	off, end := 0, 0
	if handler != nil {
		h = types.ExprString(handler)
		off = int(f.Fset.Position(handler.Pos()).Offset)
		end = int(f.Fset.Position(handler.End()).Offset)
	}
	line := f.Fset.Position(node.Pos()).Line
	if lit, ok := node.(*ast.CompositeLit); ok {
		line = f.Fset.Position(lit.Lbrace).Line
	}
	return Candidate{
		Kind:       "route",
		Pattern:    pattern,
		Method:     method,
		Path:       path,
		Handler:    h,
		Via:        via,
		File:       f.RelPath,
		Line:       line,
		Fn:         fnLabel(f, node),
		HandlerOff: off,
		HandlerEnd: end,
		TakesFunc:  takesFunc,
	}
}

// findTypedRoutes reports routes using type information (spec 6.3.2).
// modPath is the module's own path, used to accept only the module's own
// struct types as route-table entries.
func findTypedRoutes(f *load.File, modPath string, out *[]Candidate) {
	ast.Inspect(f.File, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CallExpr:
			if len(node.Args) < 2 {
				return true
			}
			fn := funcOfCall(f, node)
			if fn == nil {
				return true
			}
			via, ok := viaForFunc(fn)
			if !ok {
				return true
			}
			pattern, ok := constString(f, node.Args[0])
			if !ok || !patternRe.MatchString(pattern) {
				return true
			}
			sig := fn.Type().(*types.Signature) // viaForFunc checked it
			*out = append(*out, candidateFor(f, pattern, node.Args[1], via, node,
				isFuncType(sig.Params().At(1).Type())))
		case *ast.CompositeLit:
			c := routeTableEntry(f, modPath, node)
			if c != nil {
				*out = append(*out, *c)
			}
		}
		return true
	})
}

// funcOfCall resolves the function a call expression calls: a selection
// (field, method, or package-qualified name) or a local identifier.
func funcOfCall(f *load.File, call *ast.CallExpr) *types.Func {
	switch v := call.Fun.(type) {
	case *ast.SelectorExpr:
		return selFunc(f, v)
	case *ast.Ident:
		fn, ok := f.Info.Uses[v].(*types.Func)
		if ok {
			return fn
		}
	}
	return nil
}

// findSyntaxRoutes reports routes without type information: net/http calls by
// name, and any other x.HandleFunc/x.Handle call as a ServeMux one.
func findSyntaxRoutes(f *load.File, out *[]Candidate) {
	ast.Inspect(f.File, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) < 2 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if sel.Sel.Name != "Handle" && sel.Sel.Name != "HandleFunc" {
			return true
		}
		id, isPkg := sel.X.(*ast.Ident)
		if !isPkg {
			return true
		}
		via := "ServeMux." + sel.Sel.Name
		if id.Name == "http" {
			via = "http." + sel.Sel.Name
		}
		pattern, ok := constString(f, call.Args[0])
		if !ok || !patternRe.MatchString(pattern) {
			return true
		}
		*out = append(*out, candidateFor(f, pattern, call.Args[1], via, call,
			sel.Sel.Name == "HandleFunc"))
		return true
	})
}

// viaForFunc classifies a typed function that registers a route (spec
// 6.3.2): a method of *http.ServeMux, a net/http package function, or any
// registrar (a name like HandleOps is allowed).
func viaForFunc(fn *types.Func) (string, bool) {
	if fn.Pkg() == nil {
		return "", false
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok {
		return "", false
	}
	name := fn.Name()
	if (name == "Handle" || name == "HandleFunc") && isServeMuxMethod(sig) {
		return "ServeMux." + name, true
	}
	if (name == "Handle" || name == "HandleFunc") && fn.Pkg().Path() == "net/http" {
		return "http." + name, true
	}
	if isRegistrarSig(sig) {
		return "registrar", true
	}
	return "", false
}

// isServeMuxMethod reports whether sig is a method of *http.ServeMux (net/http).
func isServeMuxMethod(sig *types.Signature) bool {
	recv := sig.Recv()
	if recv == nil {
		return false
	}
	t := recv.Type()
	if p, ok := t.Underlying().(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	return obj.Name() == "ServeMux" && obj.Pkg() != nil && obj.Pkg().Path() == "net/http"
}

// isRegistrarSig reports whether sig is a registrar (spec 6.3.2): no results,
// a string first parameter, and a handler second parameter.
func isRegistrarSig(sig *types.Signature) bool {
	if sig.Results().Len() != 0 || sig.Params().Len() < 2 {
		return false
	}
	p0, ok := sig.Params().At(0).Type().Underlying().(*types.Basic)
	if !ok || p0.Kind() != types.String {
		return false
	}
	return isHandlerType(sig.Params().At(1).Type())
}

// isHandlerType reports whether t is http.Handler, http.HandlerFunc or
// func(http.ResponseWriter, *http.Request).
func isHandlerType(t types.Type) bool {
	switch v := t.(type) {
	case *types.Named:
		obj := v.Obj()
		if obj.Pkg() == nil || obj.Pkg().Path() != "net/http" {
			return false
		}
		return obj.Name() == "Handler" || obj.Name() == "HandlerFunc"
	case *types.Signature:
		p := v.Params()
		if p.Len() != 2 || v.Results().Len() != 0 {
			return false
		}
		w, ok := p.At(0).Type().(*types.Named)
		if !ok || w.Obj().Name() != "ResponseWriter" || w.Obj().Pkg() == nil || w.Obj().Pkg().Path() != "net/http" {
			return false
		}
		r, ok := p.At(1).Type().Underlying().(*types.Pointer)
		if !ok {
			return false
		}
		req, ok := r.Elem().(*types.Named)
		return ok && req.Obj().Name() == "Request" && req.Obj().Pkg() != nil && req.Obj().Pkg().Path() == "net/http"
	}
	return false
}

// isFuncType reports whether t's underlying type is a function.
func isFuncType(t types.Type) bool {
	_, ok := t.Underlying().(*types.Signature)
	return ok
}

// routeTableEntry reports a composite literal that is a route-table entry
// (spec 6.3.2): a composite literal of one of the module's own struct types
// (a named type declared in the module, or a struct written out in its
// code) with exactly one field holding a pattern-shaped constant string and
// at least one handler-typed field, the first of which is the handler. It
// returns nil otherwise.
func routeTableEntry(f *load.File, modPath string, lit *ast.CompositeLit) *Candidate {
	// lit may elide its type (entries of []Route{...}), so type the whole
	// literal: the outer slice literal types as []T and is rejected below.
	var st *types.Struct
	var namedObj types.Object
	switch t := f.Info.TypeOf(lit).(type) {
	case *types.Named:
		namedObj = t.Obj()
		st, _ = t.Underlying().(*types.Struct)
	case *types.Struct:
		st = t
	}
	if st == nil {
		return nil
	}
	// Types from outside the module don't count (spec 6.3.2). An anonymous
	// struct is written in the module's code, so it always counts.
	if namedObj != nil {
		pkg := namedObj.Pkg()
		if pkg == nil || (pkg.Path() != modPath && !strings.HasPrefix(pkg.Path(), modPath+"/")) {
			return nil
		}
	}
	n := st.NumFields()

	keyed := false
	for _, e := range lit.Elts {
		if _, ok := e.(*ast.KeyValueExpr); ok {
			keyed = true
			break
		}
	}

	// valueFor returns the literal's value for struct field i, keyed or not.
	valueFor := func(i int) ast.Expr {
		if !keyed {
			if i < len(lit.Elts) {
				return lit.Elts[i]
			}
			return nil
		}
		for _, e := range lit.Elts {
			ke, ok := e.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			if id, ok := ke.Key.(*ast.Ident); ok && id.Name == st.Field(i).Name() {
				return ke.Value
			}
		}
		return nil
	}

	var pattern string
	patterns := 0
	var handler ast.Expr
	var handlerFunc bool
	for i := 0; i < n; i++ {
		v := valueFor(i)
		if v == nil {
			continue
		}
		if s, ok := constString(f, v); ok && patternRe.MatchString(s) {
			patterns++
			pattern = s
		}
		if handler == nil && isHandlerType(st.Field(i).Type()) {
			handler = v
			handlerFunc = isFuncType(st.Field(i).Type())
		}
	}
	if patterns != 1 || handler == nil {
		return nil
	}
	c := candidateFor(f, pattern, handler, "route-table", lit, handlerFunc)
	return &c
}

// isGenerated reports whether the file's first comment line marks it as
// generated. The leading doc comment lives in f.Doc, not f.Comments, so both
// are considered in file order.
func isGenerated(f *ast.File) bool {
	var groups []*ast.CommentGroup
	if f.Doc != nil {
		groups = append(groups, f.Doc)
	}
	groups = append(groups, f.Comments...)
	if len(groups) == 0 {
		return false
	}
	first := groups[0]
	for _, g := range groups[1:] {
		if g.Pos() < first.Pos() {
			first = g
		}
	}
	for _, line := range strings.Split(first.Text(), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			return generatedRe.MatchString(line)
		}
	}
	return false
}
