package rewrite

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gen"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// AdoptRead is one read for AdoptFile: the toggle's environment variable,
// the flag key it becomes, and the read as scan reports it (file and line).
type AdoptRead struct {
	Name string
	Key  string
	Read scan.Read
}

// AdoptFile rewrites reads of boolean env toggles in the file whose bytes
// are src into flag checks that fall back to the old expression (spec 6.7):
// shape A wraps the whole comparison containing a read in
// flags.Enabled(C, flags.K, cmp); shape B inserts v = flags.Enabled(C,
// flags.K, v) after a `v, err := strconv.ParseBool(read)` (or `=`), or after
// the `if err != nil` without else that follows it. C is chosen as 6.5
// chooses it for jobs (adopt_context.go).
//
// reads are all of this file's reads to adopt, of any number of names, and
// are done in one pass on src, back to front: a second call on bytes the
// first one edited would look for the scan's lines after an added import had
// moved them. A read already adopted for its key is left alone. A read of any
// other shape is left alone and returned in skipped. Since 6.7 adopts no read
// of a name with a skipped one, the adopt command calls AdoptFile on every
// file first to learn the skipped reads, then on the original bytes again
// with only the names it keeps.
//
// The flags import is added as step 4 names it, and context when C needs
// it, then the file is gofmt'ed (9.3). With nothing to change, src comes back
// as it was.
func AdoptFile(src []byte, reads []AdoptRead, flagsPath string, pkg Pkg) ([]byte, []AdoptRead, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("parse: %w", err)
	}
	a := adopter{src: src, f: f, fset: fset, pkg: pkg, flags: flagImportName(f, flagsPath, pkg)}
	calls := envReadCalls(f, fset)
	taken := map[string]int{}
	var edits []Edit
	var skipped []AdoptRead
	for _, r := range reads {
		// Several reads of a name on one line are its calls there, in order.
		k := readKey(r.Name, r.Read.Line)
		i := taken[k]
		taken[k]++
		if i >= len(calls[k]) {
			skipped = append(skipped, r)
			continue
		}
		e, ok, done := a.adopt(r, calls[k][i])
		switch {
		case done:
		case ok:
			edits = append(edits, e)
		default:
			skipped = append(skipped, r)
		}
	}
	if len(edits) == 0 {
		return src, skipped, nil
	}
	edited, err := ApplyEdits(src, edits)
	if err != nil {
		return nil, skipped, fmt.Errorf("apply adopt edits: %w", err)
	}
	out, err := addFlagsImport(edited, flagsPath, a.flags)
	if err != nil {
		return nil, skipped, err
	}
	if a.needContext {
		if out, err = addImport(out, "context"); err != nil {
			return nil, skipped, err
		}
	}
	return out, skipped, nil
}

// adopter holds what every read of one AdoptFile call shares.
type adopter struct {
	src         []byte
	f           *ast.File
	fset        *token.FileSet
	pkg         Pkg
	flags       string // the flags import's name in the file (step 4)
	needContext bool   // some edit uses context.Background() without an import
}

// readCall is an os.Getenv or os.LookupEnv call with a string literal, and
// its ancestors in the file, outermost first.
type readCall struct {
	call *ast.CallExpr
	path []ast.Node
}

func readKey(name string, line int) string { return fmt.Sprintf("%s:%d", name, line) }

// envReadCalls finds every os.Getenv and os.LookupEnv call with a string
// literal in f, by name and line, in source order.
func envReadCalls(f *ast.File, fset *token.FileSet) map[string][]readCall {
	out := map[string][]readCall{}
	var stack []ast.Node
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if ce, ok := n.(*ast.CallExpr); ok {
			if name, ok := envReadName(ce); ok {
				k := readKey(name, fset.Position(ce.Pos()).Line)
				out[k] = append(out[k], readCall{call: ce, path: append([]ast.Node(nil), stack...)})
			}
		}
		stack = append(stack, n)
		return true
	})
	return out
}

// envReadName returns the variable ce reads when it is os.Getenv or
// os.LookupEnv called with a string literal.
func envReadName(ce *ast.CallExpr) (string, bool) {
	sel, ok := ce.Fun.(*ast.SelectorExpr)
	if !ok || (sel.Sel.Name != "Getenv" && sel.Sel.Name != "LookupEnv") || len(ce.Args) != 1 {
		return "", false
	}
	if recv, ok := sel.X.(*ast.Ident); !ok || recv.Name != "os" {
		return "", false
	}
	lit, ok := ce.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	return unquote(lit.Value), true
}

// adopt returns the edit for one read (ok), or done when the read is already
// adopted for its key; neither means another shape.
func (a *adopter) adopt(r AdoptRead, rc readCall) (e Edit, ok, done bool) {
	constName := gen.ConstName(r.Key)
	if bin, parent := comparisonOf(rc.path); bin != nil {
		if a.isEnabledCall(parent, constName, bin) {
			return Edit{}, false, true
		}
		off := a.fset.Position(bin.Pos()).Offset
		end := a.fset.Position(bin.End()).Offset
		return Edit{Off: off, End: end, New: fmt.Sprintf("%s.Enabled(%s, %s.%s, %s)",
			a.flags, a.context(r, rc), a.flags, constName, a.src[off:end])}, true, false
	}
	return a.shapeB(r, rc, constName)
}

// comparisonOf returns the innermost comparison that contains the read
// within its expression, and the node around that comparison. It stops at
// the first node that isn't an expression (a function literal's body is a
// statement), so the flag check stays in the read's scope.
func comparisonOf(path []ast.Node) (*ast.BinaryExpr, ast.Node) {
	for i := len(path) - 1; i >= 0; i-- {
		n := path[i]
		if _, expr := n.(ast.Expr); !expr {
			return nil, nil
		}
		if bin, ok := n.(*ast.BinaryExpr); ok && isComparison(bin.Op) {
			if i > 0 {
				return bin, path[i-1]
			}
			return bin, nil
		}
	}
	return nil, nil
}

// isComparison reports whether op is a relational operator.
func isComparison(op token.Token) bool {
	switch op {
	case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
		return true
	}
	return false
}

// isEnabledCall reports whether n is flags.Enabled(_, flags.<constName>, arg),
// with the file's name for the flags import: a read adopted already.
func (a *adopter) isEnabledCall(n ast.Node, constName string, arg ast.Expr) bool {
	ce, ok := n.(*ast.CallExpr)
	if !ok || len(ce.Args) != 3 || ce.Args[2] != arg || !a.isFlagsSel(ce.Fun, "Enabled") {
		return false
	}
	return a.isFlagsSel(ce.Args[1], constName)
}

// isFlagsSel reports whether x is <flags import>.name.
func (a *adopter) isFlagsSel(x ast.Expr, name string) bool {
	sel, ok := x.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == a.flags
}

// shapeB returns the statement to insert for a read that is the argument of
// strconv.ParseBool in `v, err := ...` or `v, err = ...` (spec 6.7): after
// the assignment, or after the next statement when that is `if err != nil`
// without else on the same err. done means that statement is there already.
func (a *adopter) shapeB(r AdoptRead, rc readCall, constName string) (e Edit, ok, done bool) {
	n := len(rc.path)
	if n < 3 {
		return Edit{}, false, false
	}
	pb, isCall := rc.path[n-1].(*ast.CallExpr)
	if !isCall || len(pb.Args) != 1 || pb.Args[0] != rc.call || !isSel(pb.Fun, "strconv", "ParseBool") {
		return Edit{}, false, false
	}
	as, isAssign := rc.path[n-2].(*ast.AssignStmt)
	if !isAssign || (as.Tok != token.DEFINE && as.Tok != token.ASSIGN) ||
		len(as.Lhs) != 2 || len(as.Rhs) != 1 || as.Rhs[0] != pb {
		return Edit{}, false, false
	}
	v, isIdent := as.Lhs[0].(*ast.Ident)
	if !isIdent || v.Name == "_" {
		return Edit{}, false, false
	}
	list := stmtList(rc.path[n-3])
	i := indexOf(list, as)
	if i < 0 {
		return Edit{}, false, false
	}
	var after ast.Stmt = as
	if errVar, ok := as.Lhs[1].(*ast.Ident); ok && errVar.Name != "_" && i+1 < len(list) {
		if next, ok := list[i+1].(*ast.IfStmt); ok && next.Init == nil && next.Else == nil && isErrCheck(next.Cond, errVar) {
			after = next
			i++
		}
	}
	if i+1 < len(list) && a.isAdoptedStmt(list[i+1], v.Name, constName) {
		return Edit{}, false, true
	}
	off := lineEnd(a.src, a.fset.Position(after.End()).Offset)
	stmt := fmt.Sprintf("\t%s = %s.Enabled(%s, %s.%s, %s)\n", v.Name, a.flags, a.context(r, rc), a.flags, constName, v.Name)
	return Edit{Off: off, End: off, New: stmt}, true, false
}

// isAdoptedStmt reports whether s is `v = flags.Enabled(_, flags.<constName>, v)`.
func (a *adopter) isAdoptedStmt(s ast.Stmt, v, constName string) bool {
	as, ok := s.(*ast.AssignStmt)
	if !ok || as.Tok != token.ASSIGN || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
		return false
	}
	if lhs, ok := as.Lhs[0].(*ast.Ident); !ok || lhs.Name != v {
		return false
	}
	ce, ok := as.Rhs[0].(*ast.CallExpr)
	if !ok || len(ce.Args) != 3 {
		return false
	}
	arg, ok := ce.Args[2].(*ast.Ident)
	return ok && arg.Name == v && a.isEnabledCall(ce, constName, ce.Args[2])
}

// isSel reports whether x is pkg.name.
func isSel(x ast.Expr, pkg, name string) bool {
	sel, ok := x.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == pkg
}

// stmtList returns the statements of a block or a case or select clause.
func stmtList(n ast.Node) []ast.Stmt {
	switch n := n.(type) {
	case *ast.BlockStmt:
		return n.List
	case *ast.CaseClause:
		return n.Body
	case *ast.CommClause:
		return n.Body
	}
	return nil
}

func indexOf(list []ast.Stmt, s ast.Stmt) int {
	for i, x := range list {
		if x == s {
			return i
		}
	}
	return -1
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
