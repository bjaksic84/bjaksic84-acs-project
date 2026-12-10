package rewrite

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gen"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// AdoptFile rewrites the reads of the boolean env toggle name in the file
// whose bytes are src into flags.Enabled checks that fall back to the old
// expression (spec 6.7, shapes A and B), using the context 6.5 chooses for
// jobs. reads are the scan.Read entries for name that point into this file
// (file and line). It splices by byte offset, back to front, then gofmts
// (spec 9.3), adding the flags import as step 4 names it and context when C
// is context.Background(). A read that matches neither shape A nor B is
// left alone and returned in skipped (spec 6.7: reporting the line is the
// adopt command's, S9b). A read is an os.Getenv or os.LookupEnv call with
// name on its line.
func AdoptFile(src []byte, name string, key string, reads []scan.Read, flagsPath string, pkg Pkg) ([]byte, []scan.Read, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("parse: %w", err)
	}
	importName := flagImportName(f, flagsPath, pkg)
	constName := gen.ConstName(key)

	var edits []Edit
	var skipped []scan.Read
	needCtx := false
	for _, r := range reads {
		call, fn := findReadCall(f, fset, r.Line, name)
		if call == nil {
			skipped = append(skipped, r)
			continue
		}
		c := contextForFunc(fn)
		if e, ok := shapeA(fset, src, f, call, c, importName, constName); ok {
			edits = append(edits, e)
			needCtx = needCtx || c == "context.Background()"
			continue
		}
		if e, ok := shapeB(src, f, fset, call, c, importName, constName); ok {
			edits = append(edits, e)
			needCtx = needCtx || c == "context.Background()"
			continue
		}
		skipped = append(skipped, r)
	}
	if len(edits) == 0 {
		return src, skipped, nil
	}
	edited, err := ApplyEdits(src, edits)
	if err != nil {
		return nil, skipped, fmt.Errorf("apply adopt edits: %w", err)
	}
	out, err := addFlagsImport(edited, flagsPath, importName)
	if err != nil {
		return nil, skipped, err
	}
	if needCtx {
		out, err = addImport(out, "context")
		if err != nil {
			return nil, skipped, err
		}
	}
	return out, skipped, nil
}

// addImport splices the import of path into src if it is missing and
// returns the gofmt'ed bytes (spec 9.3).
func addImport(src []byte, path string) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}
	if hasImport(f, path) {
		return src, nil
	}
	off, text, err := importInsertion(src, f, fset, "", path)
	if err != nil {
		return nil, err
	}
	src = append(src[:off], append([]byte(text), src[off:]...)...)
	out, err := format.Source(src)
	if err != nil {
		return nil, fmt.Errorf("gofmt: %w", err)
	}
	return out, nil
}

// shapeA returns an Edit wrapping the whole comparison that contains call
// (spec 6.7, shape A), or ok=false if call is not a direct operand of a
// comparison. Byte offsets come from the file set, not token.Pos.
func shapeA(fset *token.FileSet, src []byte, f *ast.File, call *ast.CallExpr, c, importName, constName string) (Edit, bool) {
	bin := comparisonForCall(f, call)
	if bin == nil {
		return Edit{}, false
	}
	off := fset.Position(bin.Pos()).Offset
	end := fset.Position(bin.End()).Offset
	return Edit{Off: off, End: end, New: fmt.Sprintf("%s.Enabled(%s, %s.%s, %s)",
		importName, c, importName, constName, string(src[off:end]))}, true
}

// comparisonForCall returns the comparison BinaryExpr whose left or right
// operand is call, or nil.
func comparisonForCall(f *ast.File, call *ast.CallExpr) *ast.BinaryExpr {
	var found *ast.BinaryExpr
	ast.Inspect(f, func(n ast.Node) bool {
		bin, ok := n.(*ast.BinaryExpr)
		if !ok {
			return true
		}
		if isComparison(bin.Op) && (bin.X == call || bin.Y == call) {
			found = bin
			return false
		}
		return true
	})
	return found
}

// isComparison reports whether op is a relational operator.
func isComparison(op token.Token) bool {
	switch op {
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
		return true
	}
	return false
}

// shapeB returns an Edit inserting `v = flags.Enabled(C, flags.X, v)` after
// the ParseBool assignment of call (or after the following `if err != nil`
// without else that uses the assignment's error variable), or ok=false if
// call is not a shape B read (spec 6.7, shape B).
func shapeB(src []byte, f *ast.File, fset *token.FileSet, call *ast.CallExpr, c, importName, constName string) (Edit, bool) {
	parseCall := parseBoolForCall(f, call)
	if parseCall == nil {
		return Edit{}, false
	}
	assign := assignForCall(f, parseCall)
	if assign == nil {
		return Edit{}, false
	}
	v, ok := assign.Lhs[0].(*ast.Ident)
	if !ok {
		return Edit{}, false
	}
	// The error variable, if the assignment declares one.
	var errVar *ast.Ident
	if len(assign.Lhs) >= 2 {
		errVar, _ = assign.Lhs[1].(*ast.Ident)
	}
	off := lineEnd(src, fset.Position(assign.End()).Offset)
	// When the next statement is `if err != nil { ... }` without else using
	// the assignment's error variable, insert after that if instead.
	if errVar != nil {
		if blk, idx := blockAndIndex(f, assign); blk != nil && idx+1 < len(blk.List) {
			if next, ok := blk.List[idx+1].(*ast.IfStmt); ok && next.Else == nil && isErrCheck(next.Cond, errVar) {
				off = lineEnd(src, fset.Position(next.End()).Offset)
			}
		}
	}
	stmt := fmt.Sprintf("%s = %s.Enabled(%s, %s.%s, %s)\n",
		v.Name, importName, c, importName, constName, v.Name)
	return Edit{Off: off, End: off, New: "\t" + stmt}, true
}

// parseBoolForCall returns the strconv.ParseBool call whose first argument
// is call, or nil.
func parseBoolForCall(f *ast.File, call *ast.CallExpr) *ast.CallExpr {
	var found *ast.CallExpr
	ast.Inspect(f, func(n ast.Node) bool {
		ce, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ce.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		recv, ok := sel.X.(*ast.Ident)
		if !ok || recv.Name != "strconv" || sel.Sel.Name != "ParseBool" {
			return true
		}
		if len(ce.Args) > 0 && ce.Args[0] == call {
			found = ce
			return false
		}
		return true
	})
	return found
}

// assignForCall returns the short-var declaration whose right-hand side is
// parseCall, or nil.
func assignForCall(f *ast.File, parseCall *ast.CallExpr) *ast.AssignStmt {
	var found *ast.AssignStmt
	ast.Inspect(f, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || as.Tok != token.DEFINE {
			return true
		}
		if len(as.Rhs) > 0 && as.Rhs[0] == parseCall {
			found = as
			return false
		}
		return true
	})
	return found
}

// blockAndIndex returns the BlockStmt containing stmt and the index of stmt
// in its List, or nil and 0 if stmt is not a direct list member of any
// block.
func blockAndIndex(f *ast.File, stmt ast.Stmt) (*ast.BlockStmt, int) {
	var blk *ast.BlockStmt
	var idx int
	ast.Inspect(f, func(n ast.Node) bool {
		b, ok := n.(*ast.BlockStmt)
		if !ok {
			return true
		}
		for i, s := range b.List {
			if s == stmt {
				blk = b
				idx = i
				return false
			}
		}
		return true
	})
	return blk, idx
}

// isErrCheck reports whether cond is `errVar != nil`.
func isErrCheck(cond ast.Expr, errVar *ast.Ident) bool {
	bin, ok := cond.(*ast.BinaryExpr)
	if !ok || bin.Op != token.NEQ {
		return false
	}
	lhs, ok := bin.X.(*ast.Ident)
	if !ok || lhs.Name != errVar.Name {
		return false
	}
	nilLit, ok := bin.Y.(*ast.Ident)
	return ok && nilLit.Name == "nil"
}

// findReadCall returns the os.Getenv or os.LookupEnv call with the given
// name on line and the function declaration containing it.
func findReadCall(f *ast.File, fset *token.FileSet, line int, name string) (*ast.CallExpr, *ast.FuncDecl) {
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		var found *ast.CallExpr
		ast.Inspect(fd, func(n ast.Node) bool {
			ce, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if isEnvRead(ce, name) && fset.Position(ce.Pos()).Line == line {
				found = ce
				return false
			}
			return true
		})
		if found != nil {
			return found, fd
		}
	}
	return nil, nil
}

// isEnvRead reports whether ce is os.Getenv or os.LookupEnv called with the
// string literal name.
func isEnvRead(ce *ast.CallExpr, name string) bool {
	sel, ok := ce.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	recv, ok := sel.X.(*ast.Ident)
	if !ok || recv.Name != "os" {
		return false
	}
	if sel.Sel.Name != "Getenv" && sel.Sel.Name != "LookupEnv" {
		return false
	}
	if len(ce.Args) == 0 {
		return false
	}
	lit, ok := ce.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return false
	}
	return unquote(lit.Value) == name
}

// contextForFunc picks the context expression C for the function fn
// (spec 6.5, jobs): "ctx" if a parameter named ctx has type
// context.Context, else "r.Context()" if a parameter named r has type
// *http.Request, else "context.Background()". The types are compared
// syntactically, as printed (decision D-a1: no type info reaches here).
func contextForFunc(fn *ast.FuncDecl) string {
	hasCtx, hasReq := false, false
	if fn != nil && fn.Type != nil && fn.Type.Params != nil {
		for _, p := range fn.Type.Params.List {
			for _, n := range p.Names {
				t := types.ExprString(p.Type)
				if n.Name == "ctx" && t == "context.Context" {
					hasCtx = true
				}
				if n.Name == "r" && t == "*http.Request" {
					hasReq = true
				}
			}
		}
	}
	switch {
	case hasCtx:
		return "ctx"
	case hasReq:
		return "r.Context()"
	default:
		return "context.Background()"
	}
}
