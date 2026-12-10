package load

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestContextAt checks the context a job or an adopted read gets (spec 6.5):
// ctx when a context.Context named ctx is in scope, a parameter or a local
// declared before; else r.Context() for a parameter r of type *http.Request,
// in a closure too; neither for a ctx of another type, a local ctx declared
// after, or an r that isn't a parameter.
func TestContextAt(t *testing.T) {
	src := `package main

import (
	"context"
	"net/http"
)

type Ctx struct{}

func job(ctx context.Context) { _ = "A" }

func handler(w http.ResponseWriter, r *http.Request) {
	_ = "B"
	ctx := r.Context()
	_ = "C"
	_ = ctx
}

func other(ctx *Ctx) { _ = "D" }

func main() {
	_ = "E"
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { _ = "F" })
	r := &http.Request{}
	_ = "G"
	_ = r
}
`
	dir := t.TempDir()
	for name, content := range map[string]string{"go.mod": "module example.com/c\n\ngo 1.24\n", "main.go": src} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mod, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	var file File
	for _, f := range mod.Files {
		if f.RelPath == "main.go" {
			file = f
		}
	}
	if !file.Typed {
		t.Fatal("main.go did not type-check")
	}
	for mark, want := range map[string]string{
		"A": "ctx", "B": "r.Context()", "C": "ctx", "D": "", "E": "", "F": "r.Context()", "G": "",
	} {
		got, ok := file.ContextAt(strings.Index(src, `"`+mark+`"`))
		if !ok || got != want {
			t.Errorf("at %s: got %q, %v; want %q", mark, got, ok, want)
		}
	}
	if _, ok := (File{}).ContextAt(0); ok {
		t.Error("a file without type information should give ok false")
	}
}
