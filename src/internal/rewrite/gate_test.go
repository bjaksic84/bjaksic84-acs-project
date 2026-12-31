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

// pkgOf returns the Pkg of the package containing the file at rel in mod:
// the parsed files of that package, so the import name is taken if it is
// declared at package level in any of them (PLAN S7d note 2).
func pkgOf(mod *load.Module, rel string) Pkg {
	var pkg Pkg
	var path string
	for _, f := range mod.Files {
		if f.RelPath == rel {
			path = f.PkgPath
		}
	}
	for _, f := range mod.Files {
		if f.PkgPath == path {
			pkg.Files = append(pkg.Files, f.File)
		}
	}
	pkg.Context = func(rel string, off int) (string, bool) {
		for _, f := range mod.Files {
			if f.RelPath == rel {
				return f.ContextAt(off)
			}
		}
		return "", false
	}
	return pkg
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
	var sites []Site
	for _, c := range doc.Candidates {
		if c.File == file && pick(c) {
			sites = append(sites, Site{C: c, Key: key})
		}
	}
	if len(sites) == 0 {
		t.Fatalf("no candidates in %s for %s", file, key)
	}
	src := mustRead(t, filepath.Join(dir, file))
	got, err := GateFile(src, sites, flagsPath, pkgOf(mod, file))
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

// TestGateLecturesAdminReports gates the two admin and the two reports
// route-table entries of one file under two different keys, in a single
// GateFile call over the original bytes (S7c fix 1: apply admin reports
// cannot rescan between keys, because until step 6's go get the generated
// flags package does not type-check).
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
	var sites []Site
	for _, c := range doc.Candidates {
		if c.File != "internal/admin/admin.go" {
			continue
		}
		switch {
		case strings.Contains(c.Pattern, "/admin"):
			sites = append(sites, Site{C: c, Key: "admin"})
		case strings.Contains(c.Pattern, "/reports"):
			sites = append(sites, Site{C: c, Key: "reports"})
		}
	}
	if len(sites) != 4 {
		t.Fatalf("got %d candidates, want 4: %+v", len(sites), sites)
	}
	src := mustRead(t, filepath.Join(dir, "internal", "admin", "admin.go"))
	got, err := GateFile(src, sites, "example.com/lectures/internal/flags",
		pkgOf(mod, "internal/admin/admin.go"))
	if err != nil {
		t.Fatalf("GateFile: %v", err)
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
	var sites []Site
	for _, c := range doc.Candidates {
		if c.File == "main.go" {
			sites = append(sites, Site{C: c, Key: "beta"})
		}
	}
	if len(sites) != 2 {
		t.Fatalf("got %d candidates, want 2: %+v", len(sites), sites)
	}
	src := mustRead(t, filepath.Join(root, "main.go"))
	got, err := GateFile(src, sites, "example.com/t/internal/flags",
		pkgOf(mod, "main.go"))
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

// betaSite builds a Site for the "beta" expression at the `, beta)` marker
// in src, without scanning (PLAN S7d note 2): GateFile only needs
// HandlerOff, HandlerEnd and TakesFunc.
func betaSite(t *testing.T, src []byte) Site {
	t.Helper()
	idx := strings.Index(string(src), ", beta)")
	if idx < 0 {
		t.Fatalf("no `, beta)` in src:\n%s", src)
	}
	off := idx + 2
	return Site{C: scan.Candidate{HandlerOff: off, HandlerEnd: off + len("beta")}, Key: "beta"}
}

// TestGateNameTakenInSiblingFile: a package-level "flags" declaration in
// another file of the same package has package scope, so the flags
// package must be imported as featureflags, even though the file under
// edit alone would not take the name (PLAN S7d note 2a).
func TestGateNameTakenInSiblingFile(t *testing.T) {
	src := []byte(`package web

import "net/http"

func beta(w http.ResponseWriter, r *http.Request) {}

func routes(mux *http.ServeMux) {
	http.HandleFunc("GET /beta", beta)
}
`)
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "routes.go", src, 0)
	if err != nil {
		t.Fatalf("parse routes: %v", err)
	}
	g, err := parser.ParseFile(fset, "other.go", "package web\n\nvar flags = 3\n", 0)
	if err != nil {
		t.Fatalf("parse other: %v", err)
	}
	got, err := GateFile(src, []Site{betaSite(t, src)}, "example.com/t/internal/flags",
		Pkg{Files: []*ast.File{f, g}})
	if err != nil {
		t.Fatalf("GateFile: %v", err)
	}
	gotS, err := normalizeGo(got)
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	for _, line := range []string{
		`featureflags "example.com/t/internal/flags"`,
		`http.HandleFunc("GET /beta", featureflags.Gate(featureflags.Beta, beta))`,
	} {
		if !strings.Contains(gotS, line) {
			t.Errorf("gated file missing %q:\n%s", line, gotS)
		}
	}
}

// TestGateNameTakenByGoFlagsImport: a bare import of
// github.com/jessevdk/go-flags binds the name "flags" (the package's
// declared name, not the last element of its path), so the flags package
// must be imported as featureflags. The AST alone cannot see the declared
// name, so the caller supplies it through Pkg.ImportName (PLAN S7d
// note 2b).
func TestGateNameTakenByGoFlagsImport(t *testing.T) {
	src := []byte(`package web

import (
	"net/http"

	"github.com/jessevdk/go-flags"
)

var _ = flags.Parse

func beta(w http.ResponseWriter, r *http.Request) {}

func routes(mux *http.ServeMux) {
	http.HandleFunc("GET /beta", beta)
}
`)
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "routes.go", src, 0)
	if err != nil {
		t.Fatalf("parse routes: %v", err)
	}
	pkg := Pkg{
		Files: []*ast.File{f},
		ImportName: func(fi *ast.File, imp *ast.ImportSpec) string {
			if unquote(imp.Path.Value) == "github.com/jessevdk/go-flags" {
				return "flags"
			}
			return ""
		},
	}
	got, err := GateFile(src, []Site{betaSite(t, src)}, "example.com/t/internal/flags", pkg)
	if err != nil {
		t.Fatalf("GateFile: %v", err)
	}
	gotS, err := normalizeGo(got)
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	for _, line := range []string{
		`featureflags "example.com/t/internal/flags"`,
		`http.HandleFunc("GET /beta", featureflags.Gate(featureflags.Beta, beta))`,
	} {
		if !strings.Contains(gotS, line) {
			t.Errorf("gated file missing %q:\n%s", line, gotS)
		}
	}
}

func writeModule(t *testing.T, files map[string]string) string {
	t.Helper()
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
	return root
}

func gateMain(t *testing.T, root, key, flagsPath string) string {
	t.Helper()
	mod, err := load.Load(root)
	if err != nil {
		t.Fatalf("load.Load: %v", err)
	}
	doc, err := scan.BuildDoc(root, mod)
	if err != nil {
		t.Fatalf("scan.BuildDoc: %v", err)
	}
	var sites []Site
	for _, c := range doc.Candidates {
		if c.File == "main.go" {
			sites = append(sites, Site{C: c, Key: key})
		}
	}
	if len(sites) == 0 {
		t.Fatalf("no candidates in main.go")
	}
	src := mustRead(t, filepath.Join(root, "main.go"))
	got, err := GateFile(src, sites, flagsPath, pkgOf(mod, "main.go"))
	if err != nil {
		t.Fatalf("GateFile: %v", err)
	}
	g, err := normalizeGo(got)
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	return g
}

const betaMain = `package main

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
`

// TestGateFlagsPathBase covers spec 8 and 6.5 step 4: the generated package
// is always package flags, so the import of the flags path is bare only
// under the name flags and the spliced code says flags, whatever the last
// element of the path is (S7c fix 3).
func TestGateFlagsPathBase(t *testing.T) {
	root := writeModule(t, map[string]string{
		"go.mod":  "module example.com/t\n\ngo 1.24\n",
		"main.go": betaMain,
	})
	g := gateMain(t, root, "beta", "example.com/t/ff")
	for _, line := range []string{
		`"example.com/t/ff"`,
		`{"GET /beta", flags.GateFunc(flags.Beta, beta)},`,
		`register("GET /beta2", flags.GateFunc(flags.Beta, beta))`,
	} {
		if !strings.Contains(g, line) {
			t.Errorf("gated file missing %q:\n%s", line, g)
		}
	}
	if strings.Contains(g, `ff "example.com/t/ff"`) {
		t.Errorf("flags import must be bare, got:\n%s", g)
	}
}

// TestGateExistingFlagsImport: a bare import of the flags path already in
// the file is named flags, whatever the path's last element is, and no
// second import is added (S7c fix 3).
func TestGateExistingFlagsImport(t *testing.T) {
	// The stub is package flags, because the generated package is always
	// package flags (spec 8), whatever its path.
	root := writeModule(t, map[string]string{
		"go.mod": "module example.com/t\n\ngo 1.24\n",
		"ff/ff.go": `package flags

const Beta = "beta"
`,
		"main.go": `package main

import (
	"example.com/t/ff"
	"net/http"
)

// Route is a mux pattern and its handler function.
type Route struct {
	Pattern string
	Handler http.HandlerFunc
}

var table = []Route{
	{"GET /beta", beta},
}

func main() {
	_ = flags.Beta
	register("GET /beta2", beta)
}

func register(pattern string, h http.HandlerFunc) {
	_ = pattern
	_ = h
}

func beta(w http.ResponseWriter, r *http.Request) {}
`,
	})
	g := gateMain(t, root, "beta", "example.com/t/ff")
	if n := strings.Count(g, `"example.com/t/ff"`); n != 1 {
		t.Errorf("want 1 import of the flags path, got %d:\n%s", n, g)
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

// TestGateNameTaken covers the second half of spec 6.5 step 4: when the
// name flags is already taken in the file - here a package-level var and a
// local short declaration inside the gated function - the import is named
// featureflags and the spliced code uses it (S7c fix 2).
func TestGateNameTaken(t *testing.T) {
	root := writeModule(t, map[string]string{
		"go.mod": "module example.com/t\n\ngo 1.24\n",
		"main.go": `package main

import "net/http"

// Route is a mux pattern and its handler function.
type Route struct {
	Pattern string
	Handler http.HandlerFunc
}

var flags = map[string]bool{}

var table = []Route{
	{"GET /beta", beta},
}

func main() {
	flags["started"] = true
	register("GET /beta2", beta)
}

func register(pattern string, h http.HandlerFunc) {
	_ = pattern
	_ = h
}

func beta(w http.ResponseWriter, r *http.Request) {
	flags["beta"] = true
}
`,
	})
	g := gateMain(t, root, "beta", "example.com/t/internal/flags")
	if !strings.Contains(g, `featureflags "example.com/t/internal/flags"`) {
		t.Errorf("flags import must be named featureflags:\n%s", g)
	}
	for _, line := range []string{
		`{"GET /beta", featureflags.GateFunc(featureflags.Beta, beta)},`,
		`register("GET /beta2", featureflags.GateFunc(featureflags.Beta, beta))`,
	} {
		if !strings.Contains(g, line) {
			t.Errorf("gated file missing %q:\n%s", line, g)
		}
	}
}

// TestAlreadyWrapped: a route gated for a key stays gated for it when another
// key's gate is around it or inside it (spec 6.5, Idempotence).
func TestAlreadyWrapped(t *testing.T) {
	for _, tc := range []struct {
		expr string
		want bool
	}{
		{"h", false},
		{"flags.GateFunc(flags.One, h)", true},
		{"flags.Gate(flags.One, h)", true},
		{"flags.GateFunc(flags.Two, h)", false},
		{"flags.GateFunc(flags.Two, flags.GateFunc(flags.One, h))", true},
		{"flags.GateFunc(flags.One, flags.GateFunc(flags.Two, h))", true},
		{"flags.GateFunc(flags.Two, wrap(flags.GateFunc(flags.One, h)))", false},
		{"other.GateFunc(flags.One, h)", false},
		{"flags.GateFunc(other.One, h)", false},
	} {
		if got := alreadyWrapped([]byte(tc.expr), 0, len(tc.expr), "flags", "One"); got != tc.want {
			t.Errorf("alreadyWrapped(%s) = %v, want %v", tc.expr, got, tc.want)
		}
	}
}
