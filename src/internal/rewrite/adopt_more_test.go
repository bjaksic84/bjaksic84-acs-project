package rewrite

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// txtarFiles returns the files of a txtar archive by name.
func txtarFiles(t *testing.T, path string) map[string]string {
	t.Helper()
	files := map[string]string{}
	name := ""
	for _, line := range strings.SplitAfter(string(mustRead(t, path)), "\n") {
		if strings.HasPrefix(line, "-- ") && strings.HasSuffix(strings.TrimSpace(line), " --") {
			name = strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(line), "-- "), " --")
			continue
		}
		if name != "" {
			files[name] += line
		}
	}
	return files
}

// TestAdoptSeveralNames adopts the three toggles of adopt's advanced script
// in one call, as `adopt --all` will: each read is found on the scan's line
// although the first rewrite adds an import above the others; C is
// r.Context() in a handler and ctx in a function taking one; the
// unsupported read comes back skipped with its line. The file must then be
// the script's want-main.go, but for flags.Setup(), which step 5 adds.
func TestAdoptSeveralNames(t *testing.T) {
	files := txtarFiles(t, filepath.Join(repoRoot, "tests", "scripts", "adopt", "advanced-context-and-unsupported.txtar"))
	root := writeModule(t, map[string]string{"go.mod": files["togglez/go.mod"], "main.go": files["togglez/main.go"]})
	mod, err := load.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := scan.BuildDoc(root, mod)
	if err != nil {
		t.Fatal(err)
	}
	reads := adoptReads(doc, "main.go", map[string]string{
		"FEATURE_DARK_MODE": "dark-mode", "FEATURE_FAST_PATH": "fast-path", "FEATURE_LEGACY": "legacy"})
	got, skipped, err := AdoptFile([]byte(files["togglez/main.go"]), reads, "example.com/togglez/flags", pkgOf(mod, "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if len(skipped) != 1 || skipped[0].Name != "FEATURE_LEGACY" || skipped[0].Read.Line != 30 {
		t.Errorf("skipped = %+v, want FEATURE_LEGACY at line 30", skipped)
	}
	checkGolden(t, got, []byte(strings.Replace(files["want-main.go"], "\tflags.Setup()\n", "", 1)))
}

// TestAdoptMore covers what TestAdoptShapes doesn't: C in closures, from
// locals and an aliased import, with type information and without; shape A
// on either side, through parentheses or a call, twice on a line, with the
// flags name taken; shape B with `=`, an else, another error variable, in a
// case clause, with `_`; and reads adopted already, which stay as they are.
func TestAdoptMore(t *testing.T) {
	const handler = `package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if os.Getenv("X") == "1" {
			fmt.Fprintln(w, "x")
		}
	})
}
`
	parseBool := func(body string, imports ...string) string {
		return "package main\n\nimport (\n\t\"os\"\n\t\"strconv\"\n" + strings.Join(imports, "") + ")\n\nfunc main() {\n" + body + "}\n"
	}
	tests := []struct {
		name      string
		src       string
		syntax    bool // no type information: C from the parameters
		want      []string
		notWant   []string
		unchanged bool
		skipped   int
	}{
		{name: "r in a closure", src: handler,
			want: []string{`if flags.Enabled(r.Context(), flags.X, os.Getenv("X") == "1") {`}},
		{name: "r in a closure, syntax", src: handler, syntax: true,
			want: []string{`if flags.Enabled(r.Context(), flags.X, os.Getenv("X") == "1") {`}},
		{name: "local ctx before the read", src: "package main\n\nimport (\n\t\"context\"\n\t\"os\"\n)\n\nfunc main() {\n\tctx := context.TODO()\n\tif os.Getenv(\"X\") == \"1\" {\n\t\t_ = ctx\n\t}\n}\n",
			want: []string{`if flags.Enabled(ctx, flags.X, os.Getenv("X") == "1") {`}},
		{name: "local ctx after the read", src: "package main\n\nimport (\n\t\"context\"\n\t\"os\"\n)\n\nfunc main() {\n\tok := os.Getenv(\"X\") == \"1\"\n\tctx := context.TODO()\n\t_, _ = ok, ctx\n}\n",
			want: []string{`ok := flags.Enabled(context.Background(), flags.X, os.Getenv("X") == "1")`}},
		{name: "ctx of another type", src: "package main\n\nimport \"os\"\n\ntype Ctx struct{}\n\nfunc run(ctx *Ctx) bool {\n\treturn os.Getenv(\"X\") == \"1\"\n}\n\nfunc main() { run(nil) }\n",
			want: []string{`return flags.Enabled(context.Background(), flags.X, os.Getenv("X") == "1")`, `"context"`}},
		{name: "aliased context", src: "package main\n\nimport (\n\tstdctx \"context\"\n\t\"os\"\n)\n\nfunc run(ctx stdctx.Context) bool {\n\treturn os.Getenv(\"X\") == \"1\"\n}\n\nfunc main() { _ = os.Getenv(\"X\") == \"2\"; run(stdctx.TODO()) }\n", syntax: true,
			want:    []string{`return flags.Enabled(ctx, flags.X, os.Getenv("X") == "1")`, `flags.Enabled(stdctx.Background(), flags.X, os.Getenv("X") == "2")`},
			notWant: []string{"\t\"context\"\n"}},
		{name: "read on the right", src: "package main\n\nimport \"os\"\n\nfunc main() {\n\t_ = \"true\" == os.Getenv(\"X\")\n}\n",
			want: []string{`_ = flags.Enabled(context.Background(), flags.X, "true" == os.Getenv("X"))`}},
		{name: "read in parentheses and in a call", src: "package main\n\nimport (\n\t\"os\"\n\t\"strings\"\n)\n\nfunc main() {\n\t_ = (os.Getenv(\"X\")) == \"1\"\n\t_ = strings.ToLower(os.Getenv(\"X\")) == \"true\"\n}\n",
			want: []string{`flags.Enabled(context.Background(), flags.X, (os.Getenv("X")) == "1")`, `flags.Enabled(context.Background(), flags.X, strings.ToLower(os.Getenv("X")) == "true")`}},
		{name: "two reads on a line", src: "package main\n\nimport \"os\"\n\nfunc main() {\n\t_ = os.Getenv(\"X\") == \"1\" || os.Getenv(\"X\") == \"yes\"\n}\n",
			want: []string{`_ = flags.Enabled(context.Background(), flags.X, os.Getenv("X") == "1") || flags.Enabled(context.Background(), flags.X, os.Getenv("X") == "yes")`}},
		{name: "flags taken", src: "package main\n\nimport \"os\"\n\nvar flags = 1\n\nfunc main() {\n\t_ = os.Getenv(\"X\") == \"1\"\n\t_ = flags\n}\n",
			want: []string{`_ = featureflags.Enabled(context.Background(), featureflags.X, os.Getenv("X") == "1")`}},
		{name: "a comparison around a closure", src: "package main\n\nimport \"os\"\n\nfunc main() {\n\t_ = func() string { return os.Getenv(\"X\") }() == \"1\"\n}\n",
			unchanged: true, skipped: 1},
		{name: "B with =", src: parseBool("\tvar v bool\n\tvar err error\n\tv, err = strconv.ParseBool(os.Getenv(\"X\"))\n\tif err != nil {\n\t\tv = false\n\t}\n\t_ = v\n"),
			want: []string{"\t}\n\tv = flags.Enabled(context.Background(), flags.X, v)\n\t_ = v"}},
		{name: "B with else", src: parseBool("\tv, err := strconv.ParseBool(os.Getenv(\"X\"))\n\tif err != nil {\n\t\tv = false\n\t} else {\n\t\tv = !v\n\t}\n\t_ = v\n"),
			want: []string{"ParseBool(os.Getenv(\"X\"))\n\tv = flags.Enabled(context.Background(), flags.X, v)\n\tif err != nil {"}},
		{name: "B with another error variable", src: parseBool("\terr2 := errors.New(\"x\")\n\tv, err := strconv.ParseBool(os.Getenv(\"X\"))\n\tif err2 != nil {\n\t\tv = false\n\t}\n\t_, _ = v, err\n", "\t\"errors\"\n"),
			want: []string{"ParseBool(os.Getenv(\"X\"))\n\tv = flags.Enabled(context.Background(), flags.X, v)\n\tif err2 != nil {"}},
		{name: "B in a case clause", src: parseBool("\tswitch {\n\tcase true:\n\t\tv, err := strconv.ParseBool(os.Getenv(\"X\"))\n\t\tif err != nil {\n\t\t\tv = false\n\t\t}\n\t\t_ = v\n\t}\n"),
			want: []string{"\t\t}\n\t\tv = flags.Enabled(context.Background(), flags.X, v)\n\t\t_ = v"}},
		{name: "B with _ for the value", src: parseBool("\t_, err := strconv.ParseBool(os.Getenv(\"X\"))\n\t_ = err\n"),
			unchanged: true, skipped: 1},
		{name: "A adopted already", src: "package main\n\nimport (\n\t\"context\"\n\t\"os\"\n\n\t\"example.com/t/internal/flags\"\n)\n\nfunc main() {\n\t_ = flags.Enabled(context.Background(), flags.X, os.Getenv(\"X\") == \"true\")\n}\n",
			unchanged: true},
		{name: "B adopted already", src: parseBool("\tv, err := strconv.ParseBool(os.Getenv(\"X\"))\n\tif err != nil {\n\t\tv = false\n\t}\n\tv = flags.Enabled(context.Background(), flags.X, v)\n\t_ = v\n", "\t\"context\"\n\n\t\"example.com/t/internal/flags\"\n"),
			unchanged: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := writeModule(t, map[string]string{"go.mod": "module example.com/t\n\ngo 1.24\n", "main.go": tt.src})
			// The adopted file must type-check; a stub stands in for the flags package.
			stub := "package flags\n\nimport \"context\"\n\nconst X = \"x\"\n\nfunc Enabled(context.Context, string, bool) bool { return false }\n"
			if err := os.MkdirAll(filepath.Join(root, "internal", "flags"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "internal", "flags", "flags.go"), []byte(stub), 0o644); err != nil {
				t.Fatal(err)
			}
			mod, err := load.Load(root)
			if err != nil {
				t.Fatal(err)
			}
			doc, err := scan.BuildDoc(root, mod)
			if err != nil {
				t.Fatal(err)
			}
			reads := adoptReads(doc, "main.go", map[string]string{"X": "x"})
			if len(reads) == 0 {
				t.Fatal("no reads of X")
			}
			pkg := pkgOf(mod, "main.go")
			if tt.syntax {
				pkg = Pkg{}
			}
			got, skipped, err := AdoptFile([]byte(tt.src), reads, "example.com/t/internal/flags", pkg)
			if err != nil {
				t.Fatalf("AdoptFile: %v", err)
			}
			if len(skipped) != tt.skipped {
				t.Errorf("skipped %d reads, want %d", len(skipped), tt.skipped)
			}
			if tt.unchanged {
				if string(got) != tt.src {
					t.Errorf("file changed:\n%s", got)
				}
				return
			}
			g, err := normalizeGo(got)
			if err != nil {
				t.Fatal(err)
			}
			for _, w := range tt.want {
				if !strings.Contains(g, w) {
					t.Errorf("missing %q in:\n%s", w, g)
				}
			}
			for _, w := range tt.notWant {
				if strings.Contains(string(got), w) {
					t.Errorf("unexpected %q in:\n%s", w, got)
				}
			}
			if err := os.WriteFile(filepath.Join(root, "main.go"), got, 0o644); err != nil {
				t.Fatal(err)
			}
			if mod, err := load.Load(root); err != nil || mod.IllTyped > 0 {
				t.Errorf("the adopted file doesn't type-check (%v):\n%s", err, got)
			}
		})
	}
}
