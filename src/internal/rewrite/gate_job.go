package rewrite

import (
	"fmt"
	"go/ast"
	"go/token"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// gateJob returns the edits that wrap the go statement of job c in
// if flags.Enabled(C, flags.K, true) { ... }, with C the context 6.5
// picks at that statement's position (contextAt). A job gated already for
// that key gets no edits (spec 6.5, Idempotence).
func (a *adopter) gateJob(c scan.Candidate, constName string) ([]Edit, error) {
	stmt, path, err := goStatementAt(a.f, a.fset, c.HandlerOff)
	if err != nil {
		return nil, err
	}
	if a.gatedFor(path, constName) {
		return nil, nil
	}
	off := a.fset.Position(stmt.Pos()).Offset
	end := a.fset.Position(stmt.End()).Offset
	return []Edit{
		{Off: off, End: off, New: fmt.Sprintf("if %s.Enabled(%s, %s.%s, true) {\n",
			a.flags, a.contextAt(c.File, off, path), a.flags, constName)},
		{Off: end, End: end, New: "\n}"},
	}, nil
}

// goStatementAt returns the *ast.GoStmt of f that starts at off, with its
// ancestors from the file down, outermost first. No such statement is an
// error.
func goStatementAt(f *ast.File, fset *token.FileSet, off int) (*ast.GoStmt, []ast.Node, error) {
	var stmt *ast.GoStmt
	var path []ast.Node
	var stack []ast.Node
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if gs, ok := n.(*ast.GoStmt); ok && fset.Position(gs.Pos()).Offset == off {
			stmt = gs
			path = append([]ast.Node(nil), stack...)
		}
		stack = append(stack, n)
		return true
	})
	if stmt == nil {
		return nil, nil, fmt.Errorf("no go statement at offset %d", off)
	}
	return stmt, path, nil
}

// gatedFor reports whether the go statement below path is gated already for
// constName's key (spec 6.5, Idempotence): it is the only statement in the
// body, not the else, of an if on that key's flag. An if on another key's
// flag may be in between, when the job was gated for that key later.
func (a *adopter) gatedFor(path []ast.Node, constName string) bool {
	for i := len(path) - 1; i > 0; i -= 2 {
		block, ok := path[i].(*ast.BlockStmt)
		if !ok || len(block.List) != 1 {
			return false
		}
		ifs, ok := path[i-1].(*ast.IfStmt)
		if !ok || ifs.Body != block {
			return false
		}
		switch a.gateConst(ifs.Cond) {
		case constName:
			return true
		case "":
			return false
		}
	}
	return false
}

// gateConst returns K when cond is flags.Enabled(_, flags.K, true), with the
// file's name for the flags import, and "" otherwise. The first argument is
// anything: the context the site had when the job was gated.
func (a *adopter) gateConst(cond ast.Expr) string {
	ce, ok := cond.(*ast.CallExpr)
	if !ok || len(ce.Args) != 3 || !a.isFlagsSel(ce.Fun, "Enabled") {
		return ""
	}
	def, ok := ce.Args[2].(*ast.Ident)
	if !ok || def.Name != "true" {
		return ""
	}
	flag, ok := ce.Args[1].(*ast.SelectorExpr)
	if !ok || !a.isFlagsSel(flag, flag.Sel.Name) {
		return ""
	}
	return flag.Sel.Name
}

// contextAt returns C for the job or the read at rel, off (spec 6.5, context): ctx when
// an identifier ctx of type context.Context is in scope there, else
// r.Context() when a parameter r of type *http.Request is, else
// context.Background() under the file's name for the context import (one is
// added when there is none). The caller's type information decides when
// Pkg.Context has it; otherwise the parameters of the functions in path do,
// innermost first.
func (a *adopter) contextAt(rel string, off int, path []ast.Node) string {
	c, known := "", false
	if a.pkg.Context != nil {
		c, known = a.pkg.Context(rel, off)
	}
	if !known {
		c = contextFromParams(path, importedAs(a.f, "context"), importedAs(a.f, "net/http"))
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
