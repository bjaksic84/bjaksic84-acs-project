package rewrite

import (
	"fmt"
	"go/ast"
	"go/token"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// gateJob returns the edits that wrap the go statement of job c in
// if flags.Enabled(C, flags.K, true) { ... }, with C the context 6.5
// picks at that statement's position (contextAt). When the statement is
// already the only one in the body of an if with that key's condition, it
// returns no edits (spec 6.5, Idempotence).
func (a *adopter) gateJob(c scan.Candidate, constName string) ([]Edit, error) {
	stmt, path, err := goStatementAt(a.f, a.fset, c.HandlerOff)
	if err != nil {
		return nil, err
	}
	if a.gatedFor(stmt, path, constName) {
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

// gatedFor reports whether stmt is the only statement in the body, not the
// else, of an if whose condition is flags.Enabled(_, flags.<constName>,
// true) for the same key: the job is gated already (spec 6.5, Idempotence).
func (a *adopter) gatedFor(stmt *ast.GoStmt, path []ast.Node, constName string) bool {
	if len(path) < 2 {
		return false
	}
	block, ok := path[len(path)-1].(*ast.BlockStmt)
	if !ok || len(block.List) != 1 || block.List[0] != stmt {
		return false
	}
	ifs, ok := path[len(path)-2].(*ast.IfStmt)
	if !ok || ifs.Body != block {
		return false
	}
	return a.gatedCond(ifs.Cond, constName)
}

// gatedCond reports whether cond is flags.Enabled(_, flags.<constName>,
// true), with the file's name for the flags import. The first argument is
// anything: the context the site had when the job was gated.
func (a *adopter) gatedCond(cond ast.Expr, constName string) bool {
	ce, ok := cond.(*ast.CallExpr)
	if !ok || len(ce.Args) != 3 || !a.isFlagsSel(ce.Fun, "Enabled") {
		return false
	}
	id, ok := ce.Args[2].(*ast.Ident)
	return ok && id.Name == "true" && a.isFlagsSel(ce.Args[1], constName)
}

// contextAt returns C for the job at rel, off (spec 6.5, context): ctx when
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
