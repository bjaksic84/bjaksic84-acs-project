package rewrite

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gen"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// GateFile wraps the handler expression of every route candidate in cands
// with flags.Gate or flags.GateFunc (spec 6.5) and makes sure the file
// imports the flags package. cands must all refer to the single file whose
// bytes are src. A site already wrapped for the same key is left alone
// (spec 6.5, Idempotence). The import name is chosen from the pre-edit parse,
// because the spliced text itself introduces the identifier (spec 9.3: the
// rewritten tree is never printed; the import line is spliced by position).
func GateFile(src []byte, cands []scan.Candidate, key, flagsPath string) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}
	name := flagImportName(f, flagsPath)
	constName := gen.ConstName(key)

	var edits []Edit
	for _, c := range cands {
		if alreadyWrapped(src, c.HandlerOff, c.HandlerEnd, name, constName) {
			continue
		}
		fn := "Gate"
		if c.TakesFunc {
			fn = "GateFunc"
		}
		edits = append(edits, Edit{
			Off: c.HandlerOff,
			End: c.HandlerEnd,
			New: fmt.Sprintf("%s.%s(%s.%s, %s)", name, fn, name, constName,
				string(src[c.HandlerOff:c.HandlerEnd])),
		})
	}
	if len(edits) == 0 {
		return src, nil
	}
	edited, err := ApplyEdits(src, edits)
	if err != nil {
		return nil, fmt.Errorf("apply gate edits: %w", err)
	}
	return addFlagsImport(edited, flagsPath, name)
}

// alreadyWrapped reports whether src[off:end] is already a call to
// name.Gate or name.GateFunc whose first argument is name.constName
// (spec 6.5, Idempotence).
func alreadyWrapped(src []byte, off, end int, name, constName string) bool {
	expr, err := parser.ParseExpr(string(src[off:end]))
	if err != nil {
		return false
	}
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) < 1 {
		return false
	}
	fun, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || (fun.Sel.Name != "Gate" && fun.Sel.Name != "GateFunc") {
		return false
	}
	recv, ok := fun.X.(*ast.Ident)
	if !ok || recv.Name != name {
		return false
	}
	flag, ok := call.Args[0].(*ast.SelectorExpr)
	if !ok {
		return false
	}
	if x, ok := flag.X.(*ast.Ident); !ok || x.Name != name || flag.Sel.Name != constName {
		return false
	}
	return true
}
