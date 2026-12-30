package scan

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
)

// TestCandidateJSON: a job marshals as its own struct (target, anonymous
// present even when false) and a route keeps the 6.3.2 fields, "method": ""
// included, with none of a job's fields (spec 6.3.2, 7.1).
func TestCandidateJSON(t *testing.T) {
	job := Candidate{
		ID: "job:h", Kind: "job", Target: "h", Anonymous: false,
		File: "a.go", Line: 1, Fn: "main.main",
	}
	route := Candidate{
		ID: "route:/a", Kind: "route", Pattern: "/a", Method: "",
		Path: "/a", Handler: "h", Via: "http.Handle", File: "a.go", Line: 2, Fn: "main.main",
	}
	got, err := json.Marshal([]Candidate{job, route})
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	want := `[{"id":"job:h","kind":"job","target":"h","anonymous":false,"file":"a.go","line":1,"func":"main.main"}` +
		`,{"id":"route:/a","kind":"route","pattern":"/a","method":"","path":"/a","handler":"h","via":"http.Handle","file":"a.go","line":2,"func":"main.main"}]`
	if string(got) != want {
		t.Errorf("json:\ngot  %s\nwant %s", got, want)
	}
}

// TestJobTargets checks a job's target for every callee shape (spec 7.1):
// named functions, methods through pointers and embedded fields, interface
// methods, generic calls, function values, and anonymous go func literals
// numbered per file in source order with #2 for a repeated target.
func TestJobTargets(t *testing.T) {
	files := map[string]string{
		"run/run.go": "package run\n\n" +
			"type Runner interface {\n\tRun()\n}\n\n" +
			"type W struct{}\n\n" +
			"func (w *W) Run() {}\n\n" +
			"func Of[T any](T) {}\n",
		"a/main.go": "package main\n\n" +
			"import \"example.com/x/run\"\n\n" +
			"type s struct {\n\t*run.W\n}\n\n" +
			"var h func(int)\n\n" +
			"func init() { go func() {}() }\n\n" +
			"func init() { go func() {}() }\n\n" +
			"func main() {\n" +
			"\tvar r run.Runner\n" +
			"\tvar x s\n" +
			"\tgo r.Run()\n" +
			"\tgo x.Run()\n" +
			"\tgo run.Of[int](1)\n" +
			"\tgo h(1)\n" +
			"\tfunc() {}()\n" + // a call without go: no job, and not counted
			"\tgo (func() { go func() {}() })()\n" +
			"}\n",
		"b/main.go": "package main\n\n" +
			"func main() { go func() {}() }\n",
	}
	mod := loadModule(t, files)
	want := []struct {
		id        string
		anonymous bool
	}{
		{"job:h", false},
		{"job:main.init.func1", true},
		{"job:main.init.func2", true},
		{"job:main.main.func1", true},
		{"job:main.main.func1#2", true},
		{"job:main.main.func2", true},
		{"job:run.Of", false},
		{"job:run.Runner.Run", false},
		{"job:run.W.Run", false},
	}
	got := jobCandidates(mod, nil)
	if len(got) != len(want) {
		t.Fatalf("got %d candidates %v, want %d", len(got), ids(got), len(want))
	}
	for i, w := range want {
		if got[i].ID != w.id || got[i].Anonymous != w.anonymous {
			t.Errorf("candidate %d: id %q anonymous %v, want %q %v",
				i, got[i].ID, got[i].Anonymous, w.id, w.anonymous)
		}
	}
}

func ids(cs []Candidate) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.ID
	}
	return out
}

// TestJobsWorker runs load.Load and BuildDoc in place on the worker fixture
// (spec 7.1): every go statement is a job candidate, in id order.
func TestJobsWorker(t *testing.T) {
	dir := "../../../tests/fixtures/worker"
	mod, err := load.Load(dir)
	if err != nil {
		t.Fatalf("load.Load: %v", err)
	}
	doc, err := BuildDoc(dir, mod)
	if err != nil {
		t.Fatalf("BuildDoc: %v", err)
	}
	want := []struct {
		id, fn, span string
		prefix       bool
	}{
		{"job:jobs.SendDigests", "main.main", "go jobs.SendDigests(ctx, 5)", false},
		{"job:jobs.Worker.Cleanup", "main.main", "go w.Cleanup(ctx)", false},
		{"job:jobs.Worker.Reports", "jobs.StartReports", "go w.Reports()", false},
		{"job:main.main.func1", "main.main", "go func() {", true},
	}
	if len(doc.Candidates) != len(want) {
		t.Fatalf("got %d candidates, want %d: %+v", len(doc.Candidates), len(want), doc.Candidates)
	}
	for i, w := range want {
		c := doc.Candidates[i]
		if c.ID != w.id || c.Fn != w.fn {
			t.Errorf("candidate %d: id %q func %q, want %q %q", i, c.ID, c.Fn, w.id, w.fn)
		}
		src, err := os.ReadFile(filepath.Join(dir, c.File))
		if err != nil {
			t.Fatalf("read %s: %v", c.File, err)
		}
		got := string(src[c.HandlerOff:c.HandlerEnd])
		if w.prefix {
			if !strings.HasPrefix(got, w.span) {
				t.Errorf("candidate %d: span %q does not start with %q", i, got, w.span)
			}
		} else if got != w.span {
			t.Errorf("candidate %d: span %q, want %q", i, got, w.span)
		}
	}
}

// TestJobTargetsRare: the callees TestJobTargets doesn't have (spec 7.1, 6.3):
// the predeclared error's method, which has no package, several type
// arguments, a receiver with several type parameters, and receivers named by
// an alias.
func TestJobTargetsRare(t *testing.T) {
	mod := loadModule(t, map[string]string{
		"run/run.go": "package run\n\n" +
			"type G[K comparable, V any] struct{}\n\n" +
			"func (g *G[K, V]) Go() { go func() {}() }\n\n" +
			"func Two[K comparable, V any](K, V) {}\n\n" +
			"type W struct{}\n\n" +
			"type A = W\n\n" +
			"func (a *A) Run() {}\n\n" +
			"type P = *W\n\n" +
			"func (p P) Stop() {}\n",
		"a/main.go": "package main\n\n" +
			"import \"example.com/x/run\"\n\n" +
			"func main() {\n" +
			"\tvar err error\n" +
			"\tvar g run.G[string, int]\n" +
			"\tvar w run.W\n" +
			"\tgo err.Error()\n" +
			"\tgo run.Two[string, int](\"a\", 1)\n" +
			"\tgo g.Go()\n" +
			"\tgo w.Run()\n" +
			"\tgo w.Stop()\n" +
			"}\n",
	})
	got := strings.Join(ids(jobCandidates(mod, nil)), " ")
	want := "job:err.Error job:run.G.Go job:run.G.Go.func1 job:run.Two job:run.W.Run job:run.W.Stop"
	if got != want {
		t.Errorf("ids = %s, want %s", got, want)
	}
}

// TestJobsLeftOut: a generated file and a skipped package give no jobs (spec
// 6.3), and a file that doesn't type-check gives only its anonymous ones.
func TestJobsLeftOut(t *testing.T) {
	mod := loadModule(t, map[string]string{
		"gen/gen.go":     "// Code generated by x. DO NOT EDIT.\n\npackage gen\n\nfunc F() { go F() }\n",
		"flags/flags.go": "package flags\n\nfunc F() { go F() }\n",
		"bad/main.go": "package main\n\nimport \"example.com/nope\"\n\nfunc tick() {}\n\n" +
			"func main() {\n\tgo tick()\n\tgo nope.Run()\n\tgo func() {}()\n}\n",
	})
	skip := func(f load.File) bool { return f.PkgPath == "example.com/x/flags" }
	if got := strings.Join(ids(jobCandidates(mod, skip)), " "); got != "job:main.main.func1" {
		t.Errorf("ids = %s, want job:main.main.func1 alone", got)
	}
}

// TestDuplicatesInPathOrder: #2 goes to the later file by path (spec 6.3.2,
// 7.1), also when that file's package is imported by the earlier one, and the
// document has jobs before routes, sorted by id (6.3.4).
func TestDuplicatesInPathOrder(t *testing.T) {
	file := func(pkg, imp, call string) string {
		return "package " + pkg + "\n\nimport (\n\t\"net/http\"\n" + imp + ")\n\nfunc Tick() {}\n\n" +
			"func S(m *http.ServeMux) {\n\tgo " + call + "()\n\tm.Handle(\"GET /same\", nil)\n}\n"
	}
	mod := loadModule(t, map[string]string{
		"a/a.go": file("a", "\t\"example.com/x/z\"\n", "z.Tick"),
		"z/z.go": file("z", "", "Tick"),
	})
	doc, err := BuildDoc(t.TempDir(), mod)
	if err != nil {
		t.Fatalf("BuildDoc: %v", err)
	}
	var got []string
	for _, c := range doc.Candidates {
		got = append(got, c.ID+" "+c.File)
	}
	want := []string{"job:z.Tick a/a.go", "job:z.Tick#2 z/z.go", "route:GET /same a/a.go", "route:GET /same#2 z/z.go"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("candidates = %q, want %q", got, want)
	}
}
