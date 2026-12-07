package scan

import (
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
)

// sdkCall describes one method call that counts as a use of a flag (spec
// 6.3.3): the method name, the index of the flag key argument, and the type
// of the flag value the call returns.
type sdkCall struct {
	method string
	keyIdx int
	typ    string
}

// sdkSpec describes one flag SDK flagwire recognises (spec 6.3.3). marker is
// a case-insensitive substring of the SDK's import path that identifies an
// import of it.
type sdkSpec struct {
	sdk    string
	marker string
	calls  []sdkCall
}

// vendorSDKs are the third-party flag SDKs (spec 6.3.3). The key argument
// index and the value type come from each SDK's call table in the spec.
var vendorSDKs = []sdkSpec{
	{
		sdk:    "openfeature",
		marker: "openfeature",
		calls: []sdkCall{
			{method: "BooleanValue", keyIdx: 1, typ: "boolean"},
			{method: "StringValue", keyIdx: 1, typ: "string"},
			{method: "IntValue", keyIdx: 1, typ: "int"},
			{method: "FloatValue", keyIdx: 1, typ: "float"},
			{method: "ObjectValue", keyIdx: 1, typ: "object"},
			{method: "BooleanValueDetails", keyIdx: 1, typ: "boolean"},
			{method: "StringValueDetails", keyIdx: 1, typ: "string"},
			{method: "IntValueDetails", keyIdx: 1, typ: "int"},
			{method: "FloatValueDetails", keyIdx: 1, typ: "float"},
			{method: "ObjectValueDetails", keyIdx: 1, typ: "object"},
		},
	},
	{
		sdk:    "launchdarkly",
		marker: "launchdarkly",
		calls: []sdkCall{
			{method: "BoolVariation", keyIdx: 0, typ: "boolean"},
			{method: "IntVariation", keyIdx: 0, typ: "int"},
			{method: "Float64Variation", keyIdx: 0, typ: "float"},
			{method: "StringVariation", keyIdx: 0, typ: "string"},
			{method: "JSONVariation", keyIdx: 0, typ: "object"},
			{method: "BoolVariationDetail", keyIdx: 0, typ: "boolean"},
			{method: "IntVariationDetail", keyIdx: 0, typ: "int"},
			{method: "Float64VariationDetail", keyIdx: 0, typ: "float"},
			{method: "StringVariationDetail", keyIdx: 0, typ: "string"},
			{method: "JSONVariationDetail", keyIdx: 0, typ: "object"},
		},
	},
	{
		sdk:    "unleash",
		marker: "unleash",
		calls:  []sdkCall{{method: "IsEnabled", keyIdx: 0, typ: "boolean"}},
	},
}

// flagwireCalls are the methods of the generated flags package (spec
// 6.3.4): Enabled takes the key second; Gate and GateFunc take it first.
var flagwireCalls = []sdkCall{
	{method: "Enabled", keyIdx: 1, typ: "boolean"},
	{method: "Gate", keyIdx: 0, typ: "boolean"},
	{method: "GateFunc", keyIdx: 0, typ: "boolean"},
}

// flagUses finds every use of a flag in the module: the third-party SDK
// calls of spec 6.3.3 and, when flagwire.toml names a flags package, the
// calls on that package (spec 6.3.4). The generated flags package's own
// files are skipped, as are any packages the skip predicate drops.
func flagUses(dir string, mod *load.Module, skip func(f load.File) bool) []FlagUse {
	consts := pkgConstMap(mod)
	flagsImport := flagsPackageImport(dir, mod)
	byID := map[string]*FlagUse{}
	addUse := func(sdk, key, typ, fn string, f load.File, line int) {
		if key == "" {
			return
		}
		id := sdk + ":" + key
		fu := byID[id]
		if fu == nil {
			fu = &FlagUse{ID: id, SDK: sdk, Key: key, Type: typ, Uses: []Use{}}
			byID[id] = fu
		}
		fu.Uses = append(fu.Uses, Use{File: f.RelPath, Line: line, Fn: fn})
	}
	for i := range mod.Files {
		f := &mod.Files[i]
		if isGenerated(f.File) || (skip != nil && skip(*f)) {
			continue
		}
		imports := importNames(f.File)
		for _, spec := range vendorSDKs {
			if !fileImports(imports, spec.marker) {
				continue
			}
			for _, site := range callSites(*f, spec.calls) {
				key := resolveKey(site.key, consts, f.PkgPath, imports)
				addUse(spec.sdk, key, site.typ, fnLabel(f, site.call), *f, site.line)
			}
		}
		if flagsImport != "" {
			if name, ok := imports[flagsImport]; ok {
				for _, site := range callSites(*f, flagwireCalls) {
					x, ok := site.call.Fun.(*ast.SelectorExpr)
					if !ok {
						continue
					}
					ident, ok := x.X.(*ast.Ident)
					if !ok || ident.Name != name {
						continue
					}
					key := resolveKey(site.key, consts, f.PkgPath, imports)
					addUse("flagwire", key, site.typ, fnLabel(f, site.call), *f, site.line)
				}
			}
		}
	}
	out := make([]FlagUse, 0, len(byID))
	for _, fu := range byID {
		sort.Slice(fu.Uses, func(i, j int) bool {
			if fu.Uses[i].File != fu.Uses[j].File {
				return fu.Uses[i].File < fu.Uses[j].File
			}
			return fu.Uses[i].Line < fu.Uses[j].Line
		})
		out = append(out, *fu)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// callSite is one flag call found in a file: the call expression, its 1-based
// line, the key argument and the value's type.
type callSite struct {
	call *ast.CallExpr
	line int
	key  ast.Expr
	typ  string
}

// callSites finds every call in f whose method name is in calls and that has
// enough arguments to carry the key.
func callSites(f load.File, calls []sdkCall) []callSite {
	byName := map[string]sdkCall{}
	for _, c := range calls {
		byName[c.method] = c
	}
	var sites []callSite
	ast.Inspect(f.File, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		c, ok := byName[sel.Sel.Name]
		if !ok || len(call.Args) <= c.keyIdx {
			return true
		}
		sites = append(sites, callSite{call: call, line: f.Fset.Position(call.Pos()).Line, key: call.Args[c.keyIdx], typ: c.typ})
		return true
	})
	return sites
}

// pkgConstMap collects the string constants of every loaded package, keyed by
// package import path then const name (spec 6.3.3). It reads the generated
// flags package too: its files are never reported, but its consts resolve
// keys.
func pkgConstMap(mod *load.Module) map[string]map[string]string {
	out := map[string]map[string]string{}
	for i := range mod.Files {
		f := &mod.Files[i]
		pkg := out[f.PkgPath]
		if pkg == nil {
			pkg = map[string]string{}
			out[f.PkgPath] = pkg
		}
		for _, decl := range f.File.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok || len(vs.Values) != len(vs.Names) || len(vs.Values) == 0 {
					continue
				}
				for i, name := range vs.Names {
					if lit, ok := vs.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						pkg[name.Name] = unquote(lit.Value)
					}
				}
			}
		}
	}
	return out
}

// resolveKey resolves a flag key expression (spec 6.3.3): a string literal,
// a const with a string value in the same package, or a const selected from
// an imported package (flags.Admin).
func resolveKey(e ast.Expr, consts map[string]map[string]string, pkgPath string, imports map[string]string) string {
	switch v := e.(type) {
	case *ast.BasicLit:
		if v.Kind == token.STRING {
			return unquote(v.Value)
		}
	case *ast.Ident:
		return consts[pkgPath][v.Name]
	case *ast.SelectorExpr:
		x, ok := v.X.(*ast.Ident)
		if !ok {
			return ""
		}
		// imports maps import path -> local name; look it up backwards.
		for path, local := range imports {
			if local != x.Name {
				continue
			}
			if k, ok := consts[path][v.Sel.Name]; ok {
				return k
			}
		}
	}
	return ""
}

// importNames maps each import path in f to the local name the file uses for
// it: the declared name, or the path's base name when the import is unaliased.
func importNames(f *ast.File) map[string]string {
	out := map[string]string{}
	for _, imp := range f.Imports {
		path := unquote(imp.Path.Value)
		name := ""
		if imp.Name == nil {
			name = baseName(path)
		} else if imp.Name.Name != "_" {
			name = imp.Name.Name
		}
		if name == "" {
			continue
		}
		out[path] = name
	}
	return out
}

// fileImports reports whether f imports a path containing marker, ignoring
// case.
func fileImports(imports map[string]string, marker string) bool {
	m := strings.ToLower(marker)
	for path := range imports {
		if strings.Contains(strings.ToLower(path), m) {
			return true
		}
	}
	return false
}

// flagsPackageImport returns the import path of the module's own flags
// package named by flagwire.toml, or "" when there is no such package.
func flagsPackageImport(dir string, mod *load.Module) string {
	rel := flagsPackageRel(dir)
	if rel == "" || rel == "." {
		return ""
	}
	return mod.Path + "/" + strings.ReplaceAll(rel, "\\", "/")
}

// flagsPackageRel reads the flags_package line of flagwire.toml.
func flagsPackageRel(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, "flagwire.toml"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		rest, ok := strings.CutPrefix(line, "flags_package")
		if !ok {
			continue
		}
		if v, ok := strings.CutPrefix(strings.TrimSpace(rest), "="); ok {
			return strings.Trim(strings.TrimSpace(v), `"`)
		}
		break
	}
	return ""
}

func baseName(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

func unquote(s string) string {
	if v, err := strconv.Unquote(s); err == nil {
		return v
	}
	return strings.Trim(s, `"`)
}
