package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
)

const repoRoot = "../../.."

// copyTree recursively copies src into dst, which must not exist yet.
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode())
	})
	if err != nil {
		t.Fatal(err)
	}
}

// shopCopy copies the shop fixture into a fresh directory, outside any git
// repository, and runs each of the given commands on it.
func shopCopy(t *testing.T, cmds ...[]string) string {
	t.Helper()
	dir := t.TempDir()
	copyTree(t, filepath.Join(repoRoot, "tests", "fixtures", "shop"), dir)
	for _, args := range cmds {
		args = append([]string{args[0], "--dir", dir}, args[1:]...)
		code, out, errOut := capture(t, args)
		if code != ExitOK {
			t.Fatalf("%s: code = %d, stdout %q, stderr %q", args[0], code, out, errOut)
		}
	}
	return dir
}

// shopModule is the shop after init and propose --no-llm, so apply has
// proposals to work from.
func shopModule(t *testing.T) string {
	t.Helper()
	return shopCopy(t, []string{"init"}, []string{"propose", "--no-llm"})
}

// normalizeGo mirrors the cmpgo comparison (tests/README.md): gofmt, with
// every import in a single sorted block, so import grouping doesn't matter.
// It is a local copy of tests/internal/script's NormalizeGo, which lives in
// its own module.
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
	specPath := func(spec string) string { return spec[strings.IndexByte(spec, '"'):] }
	sort.Slice(specs, func(i, j int) bool {
		pi, pj := specPath(specs[i]), specPath(specs[j])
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

// cmpGo compares the Go file at got with the one at want as cmpgo does.
func cmpGo(t *testing.T, got, want string) {
	t.Helper()
	var norm [2]string
	for i, p := range []string{got, want} {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if norm[i], err = normalizeGo(data); err != nil {
			t.Fatalf("normalize %s: %v", p, err)
		}
	}
	if norm[0] != norm[1] {
		t.Errorf("%s differs from %s:\n--- got ---\n%s\n--- want ---\n%s", got, want, norm[0], norm[1])
	}
}

// checkManifest compares flags.json's flags with want, a flags object.
func checkManifest(t *testing.T, dir, want string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "flags.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got, w struct {
		Flags map[string]any `json:"flags"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("flags.json: %v", err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.Flags, w.Flags) {
		t.Errorf("flags.json flags = %v, want %v", got.Flags, w.Flags)
	}
}

// runToStep5 runs apply with args on dir and checks that it ran steps 1 to
// 5, printed exactly wantOut, and stopped before step 6 (PLAN S7d).
func runToStep5(t *testing.T, dir string, args []string, wantOut string) {
	t.Helper()
	stopAfterStep5 = true // keep the test offline (PLAN S7e)
	t.Cleanup(func() { stopAfterStep5 = false })
	code, out, errOut := capture(t, append([]string{"apply", "--dir", dir}, args...))
	if code != ExitFail || !strings.Contains(errOut, "apply is not implemented yet") {
		t.Fatalf("code = %d, stderr %q; want %d and the not-implemented stop (stdout %q)", code, errOut, ExitFail, out)
	}
	if out != wantOut {
		t.Errorf("stdout:\n%s\nwant:\n%s", out, wantOut)
	}
}

// TestApplyShopAdmin is apply/basic-shop-admin up to step 5, offline: init,
// propose --no-llm, then apply admin gates the two /admin routes, generates
// the flags package, adds flags.Setup() to the shop's main and writes the key
// to flags.json, each as the goldens have it.
func TestApplyShopAdmin(t *testing.T) {
	dir := shopModule(t)
	runToStep5(t, dir, []string{"--no-commit", "admin"}, `gated admin: 2 routes
  internal/web/routes.go:12  GET /admin/orders
  internal/web/routes.go:13  POST /admin/orders/{id}/refund
generated internal/flags (flags.go, setup.go)
added flags.Setup() to cmd/shop/main.go
`)
	golden := filepath.Join(repoRoot, "tests", "golden")
	cmpGo(t, filepath.Join(dir, "internal/web/routes.go"), filepath.Join(golden, "shop-admin/internal/web/routes.go"))
	cmpGo(t, filepath.Join(dir, "cmd/shop/main.go"), filepath.Join(golden, "shop-admin/cmd/shop/main.go"))
	cmpGo(t, filepath.Join(dir, "internal/flags/flags.go"), filepath.Join(golden, "flags/admin/flags.go"))
	cmpGo(t, filepath.Join(dir, "internal/flags/setup.go"), filepath.Join(golden, "flags/admin/setup.go"))
	if _, err := os.Stat(filepath.Join(dir, "internal/flags/setup_ofrep.go")); err == nil {
		t.Error("setup_ofrep.go was generated, though ofrep is not a provider")
	}
	checkManifest(t, dir, `{"flags": {"admin": {"flagType": "boolean", "defaultValue": true, "description": "Routes under /admin (2 routes)"}}}`)
}

// TestApplyShopCatalogKeyForm is apply/standard-manual-candidates up to step
// 5, offline: the --key form, after init only, gates the two routes it is
// given under a new key whose description is built as in 6.4 rule 5.
func TestApplyShopCatalogKeyForm(t *testing.T) {
	dir := shopCopy(t, []string{"init"})
	runToStep5(t, dir, []string{"--no-commit", "--key", "catalog",
		"--candidate", "route:GET /products", "--candidate", "route:GET /products/{id}"}, `gated catalog: 2 routes
  internal/web/routes.go:9  GET /products
  internal/web/routes.go:10  GET /products/{id}
generated internal/flags (flags.go, setup.go)
added flags.Setup() to cmd/shop/main.go
`)
	golden := filepath.Join(repoRoot, "tests", "golden")
	cmpGo(t, filepath.Join(dir, "internal/web/routes.go"), filepath.Join(golden, "shop-catalog/internal/web/routes.go"))
	cmpGo(t, filepath.Join(dir, "internal/flags/flags.go"), filepath.Join(golden, "flags/catalog/flags.go"))
	cmpGo(t, filepath.Join(dir, "internal/flags/setup.go"), filepath.Join(golden, "flags/catalog/setup.go"))
	// The shop's main reaches the gated package, so it gets flags.Setup()
	// as in the admin golden.
	cmpGo(t, filepath.Join(dir, "cmd/shop/main.go"), filepath.Join(golden, "shop-admin/cmd/shop/main.go"))
	checkManifest(t, dir, `{"flags": {"catalog": {"flagType": "boolean", "defaultValue": true, "description": "Routes under /products (2 routes)"}}}`)
}

// TestApplyJobs is apply-jobs up to step 5, offline: the proposal form
// groups a route and two jobs under one key and apply counts both kinds in
// the gated line (spec 6.5 Output, 7.1); the --key form gates one job under a
// new key whose description is the 6.4 rule 5 jobs part.
func TestApplyJobs(t *testing.T) {
	mainSrc := "package main\n\nimport \"net/http\"\n\nfunc admin() {}\n\nfunc h(w http.ResponseWriter, r *http.Request) {}\n\nfunc main() {\n\tgo admin()\n\tgo admin()\n\thttp.HandleFunc(\"GET /admin/x\", h)\n}\n"

	// The proposal form: init and propose --no-llm put the route and the two
	// jobs under the key admin (the route's first segment, and each job's
	// target's last dot part, both slug to admin), so apply admin gates all
	// three and prints one route and two jobs.
	dir := writeModule(t, map[string]string{"main.go": mainSrc})
	for _, args := range [][]string{{"init"}, {"propose", "--no-llm"}} {
		code, out, errOut := capture(t, append([]string{args[0], "--dir", dir}, args[1:]...))
		if code != ExitOK {
			t.Fatalf("%s: code = %d, stdout %q, stderr %q", args[0], code, out, errOut)
		}
	}
	runToStep5(t, dir, []string{"--no-commit", "admin"}, `gated admin: 1 route, 2 jobs
  main.go:10  main.admin
  main.go:11  main.admin
  main.go:12  GET /admin/x
generated flags (flags.go, setup.go)
added flags.Setup() to main.go
`)

	// The --key form on a fresh copy: init only, then one job under a new
	// key, whose manifest description is the 6.4 rule 5 jobs part.
	dir2 := writeModule(t, map[string]string{"main.go": mainSrc})
	code, out, errOut := capture(t, []string{"init", "--dir", dir2})
	if code != ExitOK {
		t.Fatalf("init: code = %d, stdout %q, stderr %q", code, out, errOut)
	}
	runToStep5(t, dir2, []string{"--no-commit", "--key", "work", "--candidate", "job:main.admin"}, `gated work: 1 job
  main.go:10  main.admin
generated flags (flags.go, setup.go)
added flags.Setup() to main.go
`)
	checkManifest(t, dir2, `{"flags": {"work": {"flagType": "boolean", "defaultValue": true, "description": "Background job main.admin"}}}`)

	// One route is "1 route" without jobs too.
	runToStep5(t, dir2, []string{"--no-commit", "--key", "page", "--candidate", "route:GET /admin/x"}, `gated page: 1 route
  main.go:17  GET /admin/x
generated flags (flags.go, setup.go)
`)
}

// TestApplyKeepsOtherFlags: a flag apply didn't create stays in flags.json
// as it was, whatever its flagType and fields (5.2, PLAN S7d note 3).
func TestApplyKeepsOtherFlags(t *testing.T) {
	stopAfterStep5 = true // keep the test offline (PLAN S7e)
	t.Cleanup(func() { stopAfterStep5 = false })
	dir := shopModule(t)
	other := `{"flagType": "string", "defaultValue": "blue", "description": "Theme", "variants": {"blue": "blue"}}`
	if err := os.WriteFile(filepath.Join(dir, "flags.json"), []byte(`{"flags": {"theme": `+other+`}}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := capture(t, []string{"apply", "--dir", dir, "--no-commit", "admin"})
	if code != ExitFail || !strings.Contains(errOut, "apply is not implemented yet") {
		t.Fatalf("code = %d, stderr %q, stdout %q", code, errOut, out)
	}
	checkManifest(t, dir, fmt.Sprintf(`{"flags": {"theme": %s, "admin": {"flagType": "boolean", "defaultValue": true, "description": "Routes under /admin (2 routes)"}}}`, other))
}

// TestPkgOfContext: the rewrite.Pkg apply and adopt build answers the
// context for a position from the loaded file's types (spec 6.5, used by
// adopt's rewrites), and says it doesn't know for a file it didn't load.
func TestPkgOfContext(t *testing.T) {
	src := "package main\n\nimport \"net/http\"\n\nfunc main() {\n\thttp.HandleFunc(\"/\", func(w http.ResponseWriter, r *http.Request) { _ = \"here\" })\n}\n"
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "go.mod"), "module example.com/p\n\ngo 1.24\n")
	mustWrite(t, filepath.Join(dir, "main.go"), src)
	mod, err := load.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	pkg := pkgOf(mod, "example.com/p", importNames(mod))
	if c, ok := pkg.Context("main.go", strings.Index(src, `"here"`)); !ok || c != "r.Context()" {
		t.Errorf("Context = %q, %v; want r.Context(), true", c, ok)
	}
	if _, ok := pkg.Context("other.go", 0); ok {
		t.Error("Context for a file it didn't load should say it doesn't know")
	}
}
