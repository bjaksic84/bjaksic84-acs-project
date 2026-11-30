// Package scan reports feature-flag findings in a Go module. In S0 it counts
// route candidates syntactically; the full detections land in later slices.
package scan

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// patternRe is the shape of a route pattern (spec 6.3.2).
var patternRe = regexp.MustCompile(`^((GET|HEAD|POST|PUT|PATCH|DELETE|OPTIONS|CONNECT|TRACE) )?/\S*$`)

// generatedRe matches the first comment line of a generated file (spec 6.3).
// CommentGroup.Text strips the "//" markers, so match without them.
var generatedRe = regexp.MustCompile(`^Code generated .* DO NOT EDIT\.$`)

// Candidate is one route registration found in the module.
type Candidate struct {
	Pattern string // e.g. "GET /admin/orders" or "/healthz"
	File    string // module-relative path
	Line    int    // 1-based line of the call
}

// CountRoutes walks the Go files under root, excluding _test.go files,
// vendor/ and testdata/ directories and generated files (spec 6.3), and
// returns every HandleFunc/Handle registration whose pattern argument is a
// string literal shaped as spec 6.3.2 requires. Results are in file order,
// then line order.
func CountRoutes(root string) ([]Candidate, error) {
	fset := token.NewFileSet()
	var out []Candidate
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (name == "vendor" || name == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return fmt.Errorf("parse %s: %w", rel(root, path), err)
		}
		if isGenerated(f) {
			return nil
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || (sel.Sel.Name != "HandleFunc" && sel.Sel.Name != "Handle") {
				return true
			}
			lit, ok := call.Args[0].(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			pattern, err := strconv.Unquote(lit.Value)
			if err != nil {
				return true
			}
			if !patternRe.MatchString(pattern) {
				return true
			}
			out = append(out, Candidate{Pattern: pattern, File: rel(root, path), Line: fset.Position(call.Pos()).Line})
			return true
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan %s: %w", root, err)
	}
	return out, nil
}

// rel makes path module-relative for reporting.
func rel(root, path string) string {
	r, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return r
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

// Report renders the scan report (spec 6.3.4). In S0 only route candidates are
// detected, so the other sections are always empty.
func Report(root string) (string, error) {
	cands, err := CountRoutes(root)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("Toggles (0)\n")
	fmt.Fprintf(&b, "Candidates (%d)\n", len(cands))
	for _, c := range cands {
		fmt.Fprintf(&b, "  route  %s  %s:%d\n", c.Pattern, c.File, c.Line)
	}
	b.WriteString("Flags in use (0)\n")
	return b.String(), nil
}
