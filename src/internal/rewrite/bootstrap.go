package rewrite

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

// BootstrapMain splices flags.Setup() in as the first statement of the
// file's func main() (spec 6.5 step 5) and makes sure the file imports the
// flags package under the name the spliced call uses (spec 6.5 step 4).
// pkg is that file's package, as the caller knows it (internal/load,
// PLAN S7d note 2): the import name is taken if it is used in the file or
// at package level in the package, not only in src. src is returned
// unchanged when the file has no func main, or when main already calls
// name.Setup() (spec 6.5 step 5, idempotence).
func BootstrapMain(src []byte, flagsPath string, pkg Pkg) ([]byte, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}
	main := mainFunc(f)
	if main == nil {
		return src, nil
	}
	name := flagImportName(f, flagsPath, pkg)
	if callsSetup(main.Body, name) {
		return src, nil
	}
	edited, err := ApplyEdits(src, []Edit{setupEdit(src, fset, main, name)})
	if err != nil {
		return nil, fmt.Errorf("splice setup: %w", err)
	}
	return addFlagsImport(edited, flagsPath, name)
}

// mainFunc returns the file's package-level func main, or nil.
func mainFunc(f *ast.File) *ast.FuncDecl {
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if ok && fn.Recv == nil && fn.Name.Name == "main" {
			return fn
		}
	}
	return nil
}

// callsSetup reports whether body contains a call to name.Setup().
func callsSetup(body *ast.BlockStmt, name string) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Setup" {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == name {
			found = true
			return false
		}
		return true
	})
	return found
}

// setupEdit inserts name.Setup() so it becomes the first statement of the
// main body (spec 6.5 step 5). When the body is empty, or its first
// statement shares the opening brace's line, the call goes right after the
// brace. The gofmt in addFlagsImport normalizes the result (spec 9.3).
func setupEdit(src []byte, fset *token.FileSet, main *ast.FuncDecl, name string) Edit {
	body := main.Body
	call := name + ".Setup()"
	lbr := int(fset.Position(body.Lbrace).Offset)
	if len(body.List) > 0 {
		first := int(fset.Position(body.List[0].Pos()).Offset)
		if lineStart(src, first) == lineStart(src, lbr) {
			off := lbr + 1
			return Edit{Off: off, End: off, New: "\n\t" + call + "\n"}
		}
		off := lineStart(src, first)
		return Edit{Off: off, End: off, New: "\t" + call + "\n"}
	}
	off := lbr + 1
	return Edit{Off: off, End: off, New: "\n\t" + call + "\n"}
}
