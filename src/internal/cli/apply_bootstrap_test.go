package cli

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
)

// writeModule writes a module example.com/m with the given files into a
// fresh directory and returns it.
func writeModule(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	all := map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n"}
	for rel, content := range files {
		all[rel] = content
	}
	for rel, content := range all {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// graphModule: web has a route; mid imports web; cmd/a reaches web through
// mid; cmd/b reaches nothing; cmd/c has a route of its own; cmd/d already
// calls flags.Setup().
var graphModule = map[string]string{
	"internal/web/web.go": `package web

import "net/http"

func Routes(mux *http.ServeMux) { mux.HandleFunc("GET /a", a) }

func a(w http.ResponseWriter, r *http.Request) {}
`,
	"internal/mid/mid.go": `package mid

import "example.com/m/internal/web"

var Routes = web.Routes
`,
	"cmd/a/main.go": `package main

import (
	"net/http"

	"example.com/m/internal/mid"
)

func main() {
	mux := http.NewServeMux()
	mid.Routes(mux)
}
`,
	"cmd/b/main.go": `package main

import "fmt"

func main() { fmt.Println("b") }
`,
	"cmd/c/main.go": `package main

import "net/http"

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /c", c)
}

func c(w http.ResponseWriter, r *http.Request) {}
`,
	"cmd/d/main.go": `package main

import (
	"example.com/m/internal/flags"
	"example.com/m/internal/mid"
)

func main() {
	flags.Setup()
	_ = mid.Routes
}
`,
	"internal/flags/flags.go": `package flags

func Setup() {}
`,
}

// TestMainsNeedingSetup: a main gets flags.Setup() when it has a gated site
// or reaches one through the module's packages (spec 6.5 step 5).
func TestMainsNeedingSetup(t *testing.T) {
	mod, err := load.Load(writeModule(t, graphModule))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		gated []string
		want  []string
	}{
		{[]string{"example.com/m/internal/web"}, []string{"example.com/m/cmd/a", "example.com/m/cmd/d"}},
		{[]string{"example.com/m/internal/mid"}, []string{"example.com/m/cmd/a", "example.com/m/cmd/d"}},
		{[]string{"example.com/m/cmd/c"}, []string{"example.com/m/cmd/c"}},
		{[]string{"example.com/m/internal/flags"}, []string{"example.com/m/cmd/d"}},
		{nil, nil},
	} {
		gated := map[string]bool{}
		for _, p := range tc.gated {
			gated[p] = true
		}
		if got := mainsNeedingSetup(mod, gated); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("gated %v: mains = %v, want %v", tc.gated, got, tc.want)
		}
	}
}

// TestApplyBootstrap: cmd/a gets the call, cmd/d already has it, cmd/b is
// left alone; with no main reaching the gated code, the note is the only
// line (spec 6.5 step 5).
func TestApplyBootstrap(t *testing.T) {
	dir := writeModule(t, graphModule)
	mod, err := load.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	b := newBackup()
	gated := map[string]bool{"example.com/m/internal/web": true}
	lines, paths, err := applyBootstrap(dir, b, mod, gated, "example.com/m/internal/flags", importNames(mod))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"added flags.Setup() to cmd/a/main.go"}; !reflect.DeepEqual(lines, want) {
		t.Errorf("lines = %q, want %q", lines, want)
	}
	if want := []string{"cmd/a/main.go"}; !reflect.DeepEqual(paths, want) {
		t.Errorf("paths = %q, want %q", paths, want)
	}
	a, _ := os.ReadFile(filepath.Join(dir, "cmd/a/main.go"))
	if !strings.Contains(string(a), "func main() {\n\tflags.Setup()\n") || !strings.Contains(string(a), `"example.com/m/internal/flags"`) {
		t.Errorf("cmd/a/main.go:\n%s", a)
	}
	for _, rel := range []string{"cmd/b/main.go", "cmd/d/main.go"} {
		got, _ := os.ReadFile(filepath.Join(dir, rel))
		if string(got) != graphModule[rel] {
			t.Errorf("%s changed:\n%s", rel, got)
		}
	}
	if _, ok := b.originals[filepath.Join(dir, "cmd/a/main.go")]; !ok {
		t.Error("cmd/a/main.go was not backed up before it changed")
	}

	var notePaths []string
	lines, notePaths, err = applyBootstrap(dir, newBackup(), mod, map[string]bool{"example.com/m/internal/other": true}, "example.com/m/internal/flags", importNames(mod))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{noMainNote}; !reflect.DeepEqual(lines, want) {
		t.Errorf("lines = %q, want %q", lines, want)
	}
	if len(notePaths) != 0 {
		t.Errorf("paths = %q, want empty for the no-main note", notePaths)
	}
}

// flagsImportName runs apply --key beta on a module after init and returns
// the name the gated file imports the flags package under.
func flagsImportName(t *testing.T, files map[string]string) string {
	t.Helper()
	stopAfterStep5 = true // keep the test offline (PLAN S7e)
	t.Cleanup(func() { stopAfterStep5 = false })
	dir := writeModule(t, files)
	if code, out, errOut := capture(t, []string{"init", "--dir", dir}); code != ExitOK {
		t.Fatalf("init: code %d, stdout %q, stderr %q", code, out, errOut)
	}
	code, out, errOut := capture(t, []string{"apply", "--dir", dir, "--no-commit", "--key", "beta", "--candidate", "route:GET /beta"})
	if code != ExitFail || !strings.Contains(errOut, "apply is not implemented yet") {
		t.Fatalf("apply: code %d, stdout %q, stderr %q", code, out, errOut)
	}
	src, err := os.ReadFile(filepath.Join(dir, "internal/web/routes.go"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := parser.ParseFile(token.NewFileSet(), "", src, 0)
	if err != nil {
		t.Fatalf("routes.go no longer parses: %v\n%s", err, src)
	}
	for _, imp := range f.Imports {
		if imp.Path.Value == `"example.com/m/internal/flags"` {
			name := "flags"
			if imp.Name != nil {
				name = imp.Name.Name
			}
			if !strings.Contains(string(src), name+".GateFunc("+name+".Beta, beta)") {
				t.Errorf("the site doesn't use %s:\n%s", name, src)
			}
			return name
		}
	}
	t.Fatalf("routes.go doesn't import the flags package:\n%s", src)
	return ""
}

const betaRoutes = `
func beta(w http.ResponseWriter, r *http.Request) {}

func Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /beta", beta)
}
`

// TestApplyFlagsTakenByBareImport: a bare import of a package named flags
// under another path (github.com/jessevdk/go-flags) takes the name; apply
// knows it from internal/load (PLAN S7d note 2).
func TestApplyFlagsTakenByBareImport(t *testing.T) {
	name := flagsImportName(t, map[string]string{
		"internal/goflags/go-flags.go": "package flags\n\nvar Verbose bool\n",
		"internal/web/routes.go": `package web

import (
	"net/http"

	"example.com/m/internal/goflags"
)

var _ = flags.Verbose
` + betaRoutes,
	})
	if name != "featureflags" {
		t.Errorf("import name = %q, want featureflags", name)
	}
}

// TestApplyFlagsTakenInSiblingFile: a package-level flags in another file of
// the package takes the name for the whole package (PLAN S7d note 2).
func TestApplyFlagsTakenInSiblingFile(t *testing.T) {
	name := flagsImportName(t, map[string]string{
		"internal/web/opts.go":   "package web\n\nvar flags = []string{\"-v\"}\n",
		"internal/web/routes.go": "package web\n\nimport \"net/http\"\n" + betaRoutes,
	})
	if name != "featureflags" {
		t.Errorf("import name = %q, want featureflags", name)
	}
}
