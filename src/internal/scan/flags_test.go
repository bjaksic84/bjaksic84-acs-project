package scan

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
)

// parseFile parses src as the file rel in package pkgPath.
func parseFile(t *testing.T, pkgPath, rel, src string) load.File {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, rel, src, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", rel, err)
	}
	return load.File{PkgPath: pkgPath, RelPath: rel, Fset: fset, File: f}
}

func TestResolveKey(t *testing.T) {
	consts := map[string]map[string]string{
		"example.com/demo":       {"Local": "local-key"},
		"example.com/demo/flags": {"Alpha": "alpha"},
		"example.com/demo/other": {"Alpha": "other-alpha"},
	}
	imports := map[string]string{
		"example.com/demo/flags": "flags",
		"example.com/demo/other": "other",
		"net/http":               "http",
	}
	tests := []struct {
		name    string
		expr    string
		pkgPath string
		want    string
	}{
		{"string literal", `"plain"`, "example.com/demo", "plain"},
		{"same-package const", `Local`, "example.com/demo", "local-key"},
		{"selected const", `flags.Alpha`, "example.com/demo", "alpha"},
		{"selected const other package", `other.Alpha`, "example.com/demo", "other-alpha"},
		{"unknown local name", `nope.Alpha`, "example.com/demo", ""},
		{"name not a const", `flags.Missing`, "example.com/demo", ""},
		{"same-package name not a const", `Missing`, "example.com/demo", ""},
		{"non-string literal", `1`, "example.com/demo", ""},
		{"call expression", `f()`, "example.com/demo", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			expr, err := parser.ParseExpr(tc.expr)
			if err != nil {
				t.Fatalf("parse expr: %v", err)
			}
			if got := resolveKey(expr, consts, tc.pkgPath, imports); got != tc.want {
				t.Errorf("resolveKey(%s) = %q, want %q", tc.expr, got, tc.want)
			}
		})
	}
}

func TestCallSites(t *testing.T) {
	src := `package app

import "context"

func f(ctx context.Context) {
	client.BooleanValue(ctx, "k1", false)
	client.StringValueDetails(ctx, "k2", "")
	g.SomeOther("x", "y")
}
`
	f := parseFile(t, "example.com/demo/app", "app/app.go", src)
	sites := callSites(f, vendorSDKs[0].calls) // openfeature table
	if len(sites) != 2 {
		t.Fatalf("got %d sites, want 2: %+v", len(sites), sites)
	}
	if sites[0].line != 6 || keyText(sites[0].key) != "k1" || sites[0].typ != "boolean" {
		t.Errorf("site 0 = line %d key %q type %s", sites[0].line, keyText(sites[0].key), sites[0].typ)
	}
	if sites[1].line != 7 || keyText(sites[1].key) != "k2" || sites[1].typ != "string" {
		t.Errorf("site 1 = line %d key %q type %s", sites[1].line, keyText(sites[1].key), sites[1].typ)
	}
}

// keyText renders a key expression for test assertions.
func keyText(e ast.Expr) string {
	if lit, ok := e.(*ast.BasicLit); ok {
		return unquote(lit.Value)
	}
	return ""
}

// TestFileImports checks, for each SDK, that the exact import paths from
// 6.3.3 are detected and a path that only contains the SDK's name isn't.
func TestFileImports(t *testing.T) {
	tests := []struct {
		name    string
		paths   []string
		imports map[string]string
		want    bool
	}{
		{"openfeature exact", vendorSDKs[0].paths,
			map[string]string{"github.com/open-feature/go-sdk/openfeature": "openfeature"}, true},
		{"openfeature app's own package", vendorSDKs[0].paths,
			map[string]string{"example.com/demo/internal/openfeature": "openfeature"}, false},
		{"launchdarkly v6 exact", vendorSDKs[1].paths,
			map[string]string{"github.com/launchdarkly/go-server-sdk/v6": "ld"}, true},
		{"launchdarkly v7 exact", vendorSDKs[1].paths,
			map[string]string{"github.com/launchdarkly/go-server-sdk/v7": "ld"}, true},
		{"launchdarkly name-only v5", vendorSDKs[1].paths,
			map[string]string{"gopkg.in/launchdarkly/go-server-sdk.v5": "ld"}, false},
		{"unleash v5 exact", vendorSDKs[2].paths,
			map[string]string{"github.com/Unleash/unleash-go-sdk/v5": "unleash"}, true},
		{"unleash v6 exact", vendorSDKs[2].paths,
			map[string]string{"github.com/Unleash/unleash-go-sdk/v6": "unleash"}, true},
		{"unleash name-only client", vendorSDKs[2].paths,
			map[string]string{"github.com/Unleash/unleash-client-go/v4": "unleash"}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := fileImports(tc.imports, tc.paths); got != tc.want {
				t.Errorf("fileImports(%v) = %v, want %v", tc.imports, got, tc.want)
			}
		})
	}
}

func TestImportNames(t *testing.T) {
	src := `package app

import (
	"fmt"

	ld "github.com/launchdarkly/ld"
	_ "github.com/underscore/d"
)
`
	f := parseFile(t, "example.com/demo/app", "app/app.go", src)
	got := importNames(f.File)
	want := map[string]string{
		"fmt":                        "fmt",
		"github.com/launchdarkly/ld": "ld",
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("imports[%s] = %q, want %q", k, got[k], v)
		}
	}
	if _, ok := got["github.com/underscore/d"]; ok {
		t.Errorf("blank import should not be named")
	}
}

func TestPkgConstMap(t *testing.T) {
	src := `package demo

const (
	A = "a"
	B = 1
	C = "c" + "d"
)

var V = "v"
`
	f := parseFile(t, "example.com/demo", "demo.go", src)
	mod := &load.Module{Path: "example.com/demo", Files: []load.File{f}}
	got := pkgConstMap(mod)
	if got["example.com/demo"]["A"] != "a" {
		t.Errorf("A = %q, want a", got["example.com/demo"]["A"])
	}
	if _, ok := got["example.com/demo"]["B"]; ok {
		t.Errorf("non-string const B must not be collected")
	}
	if _, ok := got["example.com/demo"]["V"]; ok {
		t.Errorf("var V must not be collected")
	}
}

func TestFlagUses(t *testing.T) {
	app := parseFile(t, "example.com/demo/app", "app/app.go", `package app

import (
	"context"

	"example.com/demo/internal/flags"
)

func Handle(ctx context.Context) {
	if flags.GateFunc(flags.Alpha, doA) {
	}
	_ = flags.Enabled(ctx, "beta", false)
}
`)
	flagsPkg := parseFile(t, "example.com/demo/internal/flags", "internal/flags/flags.go", `// Code generated by flagwire. DO NOT EDIT.
package flags

import (
	"context"

	"github.com/open-feature/go-sdk/openfeature"
)

const (
	Alpha = "alpha"
)

var client = openfeature.NewDefaultClient()

func Enabled(ctx context.Context, key string, def bool) bool {
	return client.BooleanValue(ctx, key, def, openfeature.EvaluationContext{})
}
`)
	mod := &load.Module{Path: "example.com/demo", Files: []load.File{app, flagsPkg}}
	dir := t.TempDir()
	toml := []byte("flags_package = \"internal/flags\"\n")
	if err := os.WriteFile(filepath.Join(dir, "flagwire.toml"), toml, 0o644); err != nil {
		t.Fatal(err)
	}
	uses := flagUses(dir, mod, flagsPackageSkip(dir, mod))
	if len(uses) != 2 {
		t.Fatalf("got %d flags, want 2: %+v", len(uses), uses)
	}
	if uses[0].ID != "flagwire:alpha" || uses[0].Key != "alpha" || uses[0].Type != "boolean" {
		t.Errorf("flag 0 = %+v", uses[0])
	}
	if len(uses[0].Uses) != 1 || uses[0].Uses[0].File != "app/app.go" ||
		uses[0].Uses[0].Line != 10 || uses[0].Uses[0].Fn != "app.Handle" {
		t.Errorf("flag 0 uses = %+v", uses[0].Uses)
	}
	if uses[1].ID != "flagwire:beta" {
		t.Errorf("flag 1 id = %q", uses[1].ID)
	}
	if len(uses[1].Uses) != 1 || uses[1].Uses[0].Line != 12 {
		t.Errorf("flag 1 uses = %+v", uses[1].Uses)
	}
}

func TestFlagUsesNonFlagsReceiver(t *testing.T) {
	// Enabled/Gate/GateFunc called on a receiver that is not the flags
	// package (spec 6.3.3) must be ignored, not panic.
	app := parseFile(t, "example.com/demo/app", "app/app.go", `package app

import (
	"context"
	"log/slog"

	"example.com/demo/internal/flags"
)

func Handle(ctx context.Context) {
	if slog.Default().Enabled(ctx, slog.LevelInfo) {
	}
	if flags.Gate("beta") {
	}
}
`)
	flagsPkg := parseFile(t, "example.com/demo/internal/flags", "internal/flags/flags.go", `// Code generated by flagwire. DO NOT EDIT.
package flags

const (
	Beta = "beta"
)
`)
	mod := &load.Module{Path: "example.com/demo", Files: []load.File{app, flagsPkg}}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "flagwire.toml"), []byte("flags_package = \"internal/flags\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	uses := flagUses(dir, mod, flagsPackageSkip(dir, mod))
	if len(uses) != 1 {
		t.Fatalf("got %d flags, want 1 (only beta): %+v", len(uses), uses)
	}
	if uses[0].ID != "flagwire:beta" {
		t.Errorf("flag 0 id = %q, want flagwire:beta", uses[0].ID)
	}
}

func TestFlagUsesWithoutManifest(t *testing.T) {
	app := parseFile(t, "example.com/demo/app", "app/app.go", `package app

import "example.com/demo/internal/flags"

func Handle() {
	_ = flags.Enabled(nil, "beta", false)
}
`)
	mod := &load.Module{Path: "example.com/demo", Files: []load.File{app}}
	// No flagwire.toml: flagwire calls are not recognised.
	dir := t.TempDir()
	if uses := flagUses(dir, mod, flagsPackageSkip(dir, mod)); len(uses) != 0 {
		t.Fatalf("got %d flags without flagwire.toml, want 0: %+v", len(uses), uses)
	}
}
