package rewrite

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/gen"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// Site is one gating site: the candidate that names it, and the key it is
// gated under (spec 6.5).
type Site struct {
	C   scan.Candidate
	Key string
}

// GateFile wraps the handler expression of every site in sites with
// flags.Gate or flags.GateFunc (spec 6.5) and makes sure the file imports
// the flags package. sites must all refer to the single file whose bytes
// are src. pkg is that file's package, as the caller knows it
// (internal/load, PLAN S7d note 2): the import name is taken if it is used
// in the file or at package level in the package, not only in src. The
// sites of all keys are spliced in one pass over the original bytes, back
// to front, so every offset stays valid without rescanning (spec 9.3). A
// site already wrapped for the same key is left alone (spec 6.5,
// Idempotence). The import name is chosen from the pre-edit parse, because
// the spliced text itself introduces the identifier (spec 9.3: the
// rewritten tree is never printed; the import line is spliced by position).
func GateFile(src []byte, sites []Site, flagsPath string, pkg Pkg) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}
	name := flagImportName(f, flagsPath, pkg)
	a := &adopter{src: src, f: f, fset: fset, pkg: pkg, flags: name}

	var edits []Edit
	for _, s := range sites {
		c := s.C
		constName := gen.ConstName(s.Key)
		if c.Kind == "job" {
			e, err := a.gateJob(c, constName)
			if err != nil {
				return nil, fmt.Errorf("gate job %s: %w", c.Target, err)
			}
			edits = append(edits, e...)
			continue
		}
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
	out, err := addFlagsImport(edited, flagsPath, name)
	if err != nil {
		return nil, err
	}
	if a.needContext {
		out, err = addImport(out, "context")
		if err != nil {
			return nil, err
		}
	}
	return out, nil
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
