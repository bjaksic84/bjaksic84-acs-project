package rewrite

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// normalizeGo mirrors the cmpgo comparison (tests/README.md): gofmt, with
// every import in a single sorted block. It is a local copy of
// tests/internal/script's NormalizeGo, which lives in its own module.
func normalizeGo(src []byte) (string, error) {
	formatted, err := format.Source(src)
	if err != nil {
		return "", err
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", formatted, parser.ParseComments)
	if err != nil {
		return "", err
	}
	var specs []string
	start, end := -1, -1
	for _, d := range f.Decls {
		gd, ok := d.(*ast.GenDecl)
		if !ok || gd.Tok != token.IMPORT {
			continue
		}
		if start < 0 {
			start = fset.Position(gd.Pos()).Offset
		}
		end = fset.Position(gd.End()).Offset
		for _, s := range gd.Specs {
			is := s.(*ast.ImportSpec)
			line := is.Path.Value
			if is.Name != nil {
				line = is.Name.Name + " " + line
			}
			specs = append(specs, line)
		}
	}
	if start < 0 {
		return string(formatted), nil
	}
	sort.Slice(specs, func(i, j int) bool {
		pi, pj := importPath(specs[i]), importPath(specs[j])
		if pi != pj {
			return pi < pj
		}
		return specs[i] < specs[j]
	})
	var b bytes.Buffer
	b.Write(formatted[:start])
	b.WriteString("import (\n")
	for _, s := range specs {
		b.WriteString("\t" + s + "\n")
	}
	b.WriteString(")")
	b.Write(formatted[end:])
	out, err := format.Source(b.Bytes())
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func importPath(spec string) string {
	if i := strings.IndexByte(spec, '"'); i >= 0 {
		return spec[i:]
	}
	return spec
}

// diffStrings reports the lines that differ between a and b.
func diffStrings(a, b string) string {
	al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
	var out strings.Builder
	for i := 0; i < len(al) && i < len(bl); i++ {
		if al[i] != bl[i] {
			fmt.Fprintf(&out, "- %s\n+ %s\n", al[i], bl[i])
		}
	}
	for i := len(bl); i < len(al); i++ {
		fmt.Fprintf(&out, "- %s\n", al[i])
	}
	for i := len(al); i < len(bl); i++ {
		fmt.Fprintf(&out, "+ %s\n", bl[i])
	}
	return out.String()
}

const repoRoot = "../../.."

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return b
}

// copyDir copies the fixture module tree so a fresh scan can run on a gated
// file.
func copyDir(t *testing.T, srcDir, dstDir string) error {
	t.Helper()
	return filepath.Walk(srcDir, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcDir, p)
		if err != nil {
			return err
		}
		if info.IsDir() {
			return os.MkdirAll(filepath.Join(dstDir, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dstDir, rel), b, 0o644)
	})
}

// gateFixture runs scan on the fixture module and gates the candidates of
// one of its files, as apply will (PLAN S7b).
func gateFixture(t *testing.T, fixture, file, key, flagsPath string, pick func(c scan.Candidate) bool) []byte {
	t.Helper()
	dir := filepath.Join(repoRoot, "tests", "fixtures", fixture)
	mod, err := load.Load(dir)
	if err != nil {
		t.Fatalf("load.Load: %v", err)
	}
	doc, err := scan.BuildDoc(dir, mod)
	if err != nil {
		t.Fatalf("scan.BuildDoc: %v", err)
	}
	var cands []scan.Candidate
	for _, c := range doc.Candidates {
		if c.File == file && pick(c) {
			cands = append(cands, c)
		}
	}
	if len(cands) == 0 {
		t.Fatalf("no candidates in %s for %s", file, key)
	}
	src := mustRead(t, filepath.Join(dir, file))
	got, err := GateFile(src, cands, key, flagsPath)
	if err != nil {
		t.Fatalf("GateFile: %v", err)
	}
	return got
}

func checkGolden(t *testing.T, got, want []byte) {
	t.Helper()
	g, err := normalizeGo(got)
	if err != nil {
		t.Fatalf("normalize got: %v", err)
	}
	w, err := normalizeGo(want)
	if err != nil {
		t.Fatalf("normalize want: %v", err)
	}
	if g != w {
		t.Errorf("gated file differs from golden:\n%s", diffStrings(g, w))
	}
}

func TestGateShopAdmin(t *testing.T) {
	got := gateFixture(t, "shop", "internal/web/routes.go", "admin",
		"example.com/shop/internal/flags",
		func(c scan.Candidate) bool { return strings.Contains(c.Pattern, "/admin") })
	want := mustRead(t, filepath.Join(repoRoot, "tests", "golden", "shop-admin",
		"internal", "web", "routes.go"))
	checkGolden(t, got, want)
}

func TestGateShopCatalog(t *testing.T) {
	got := gateFixture(t, "shop", "internal/web/routes.go", "catalog",
		"example.com/shop/internal/flags",
		func(c scan.Candidate) bool { return strings.Contains(c.Pattern, "/products") })
	want := mustRead(t, filepath.Join(repoRoot, "tests", "golden", "shop-catalog",
		"internal", "web", "routes.go"))
	checkGolden(t, got, want)
}

// stubFlags is a stand-in for the generated flags package (spec 8): the
// fixture module has no OpenFeature SDK dependency, so the real generated
// file would not type-check. It exists only so the tmp module rescan finds
// typed candidates, as apply's module would.
const stubFlags = `// Package flags is a test stub of the generated flags package.
package flags

import "net/http"

const (
	Admin   = "admin"
	Reports = "reports"
)

// Gate returns h guarded by key.
func Gate(key string, h http.Handler) http.Handler { return h }

// GateFunc is Gate for handler functions.
func GateFunc(key string, f func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return http.HandlerFunc(f)
}
`

func TestGateLecturesAdminReports(t *testing.T) {
	dir := filepath.Join(repoRoot, "tests", "fixtures", "lectures")
	mod, err := load.Load(dir)
	if err != nil {
		t.Fatalf("load.Load: %v", err)
	}
	doc, err := scan.BuildDoc(dir, mod)
	if err != nil {
		t.Fatalf("scan.BuildDoc: %v", err)
	}
	src := mustRead(t, filepath.Join(dir, "internal", "admin", "admin.go"))
	var admin []scan.Candidate
	for _, c := range doc.Candidates {
		if c.File == "internal/admin/admin.go" && strings.Contains(c.Pattern, "/admin") {
			admin = append(admin, c)
		}
	}
	if len(admin) != 2 {
		t.Fatalf("got %d admin candidates, want 2: %+v", len(admin), admin)
	}
	flagsPath := "example.com/lectures/internal/flags"
	got, err := GateFile(src, admin, "admin", flagsPath)
	if err != nil {
		t.Fatalf("GateFile admin: %v", err)
	}
	// The first gate shifts every offset after the import, so the reports
	// candidates must come from a fresh scan of the gated file (as apply
	// rescans before each key).
	tmp := t.TempDir()
	if err := copyDir(t, dir, tmp); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(tmp, "internal", "flags"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmp, "internal", "flags", "flags.go"), []byte(stubFlags), 0o644); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(tmp, "internal", "admin", "admin.go")
	if err := os.WriteFile(p, got, 0o644); err != nil {
		t.Fatal(err)
	}
	mod2, err := load.Load(tmp)
	if err != nil {
		t.Fatalf("load.Load tmp: %v", err)
	}
	doc2, err := scan.BuildDoc(tmp, mod2)
	if err != nil {
		t.Fatalf("scan.BuildDoc tmp: %v", err)
	}
	var reports []scan.Candidate
	for _, c := range doc2.Candidates {
		if c.File == "internal/admin/admin.go" && strings.Contains(c.Pattern, "/reports") {
			reports = append(reports, c)
		}
	}
	if len(reports) != 2 {
		t.Fatalf("got %d reports candidates, want 2: %+v", len(reports), reports)
	}
	got, err = GateFile(mustRead(t, p), reports, "reports", flagsPath)
	if err != nil {
		t.Fatalf("GateFile reports: %v", err)
	}
	want := mustRead(t, filepath.Join(repoRoot, "tests", "golden", "lectures-admin-reports",
		"internal", "admin", "admin.go"))
	checkGolden(t, got, want)
}

// TestGateFuncTypes covers the GateFunc half of 6.5's table, which the
// fixtures' goldens don't exercise: a function-typed registrar parameter
// and a function-typed table field.
func TestGateFuncTypes(t *testing.T) {
	files := map[string]string{
		"go.mod": "module example.com/t\n\ngo 1.24\n",
		"main.go": `package main

import "net/http"

// Route is a mux pattern and its handler function.
type Route struct {
	Pattern string
	Handler http.HandlerFunc
}

var table = []Route{
	{"GET /beta", beta},
}

func main() {
	register("GET /beta2", beta)
}

func register(pattern string, h http.HandlerFunc) {
	_ = pattern
	_ = h
}

func beta(w http.ResponseWriter, r *http.Request) {}
`,
	}
	root := t.TempDir()
	for rel, content := range files {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mod, err := load.Load(root)
	if err != nil {
		t.Fatalf("load.Load: %v", err)
	}
	doc, err := scan.BuildDoc(root, mod)
	if err != nil {
		t.Fatalf("scan.BuildDoc: %v", err)
	}
	var cands []scan.Candidate
	for _, c := range doc.Candidates {
		if c.File == "main.go" {
			cands = append(cands, c)
		}
	}
	if len(cands) != 2 {
		t.Fatalf("got %d candidates, want 2: %+v", len(cands), cands)
	}
	src := mustRead(t, filepath.Join(root, "main.go"))
	got, err := GateFile(src, cands, "beta", "example.com/t/internal/flags")
	if err != nil {
		t.Fatalf("GateFile: %v", err)
	}
	g, err := normalizeGo(got)
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	for _, line := range []string{
		`{"GET /beta", flags.GateFunc(flags.Beta, beta)},`,
		`register("GET /beta2", flags.GateFunc(flags.Beta, beta))`,
	} {
		if !strings.Contains(g, line) {
			t.Errorf("gated file missing %q:\n%s", line, g)
		}
	}
}
