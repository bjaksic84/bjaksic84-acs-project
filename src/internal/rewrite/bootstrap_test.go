package rewrite

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// TestBootstrapShopAdmin bootstraps the untouched shop main: the golden
// main gains the flags import and flags.Setup() as main's first statement.
func TestBootstrapShopAdmin(t *testing.T) {
	src := mustRead(t, filepath.Join(repoRoot, "tests", "fixtures", "shop",
		"cmd", "shop", "main.go"))
	got, err := BootstrapMain(src, "example.com/shop/internal/flags", Pkg{})
	if err != nil {
		t.Fatalf("BootstrapMain: %v", err)
	}
	want := mustRead(t, filepath.Join(repoRoot, "tests", "golden", "shop-admin",
		"cmd", "shop", "main.go"))
	checkGolden(t, got, want)
}

// TestBootstrapLecturesAdminReports: main itself has no gated site, but it
// imports the admin package that has one, so it gets the import and
// flags.Setup() too (spec 6.5 step 5, transitive within the module).
func TestBootstrapLecturesAdminReports(t *testing.T) {
	src := mustRead(t, filepath.Join(repoRoot, "tests", "fixtures", "lectures",
		"cmd", "lectures", "main.go"))
	got, err := BootstrapMain(src, "example.com/lectures/internal/flags", Pkg{})
	if err != nil {
		t.Fatalf("BootstrapMain: %v", err)
	}
	want := mustRead(t, filepath.Join(repoRoot, "tests", "golden", "lectures-admin-reports",
		"cmd", "lectures", "main.go"))
	checkGolden(t, got, want)
}

// TestBootstrapLecturesLogin gates the two login sites in main's run()
// first (S7b), then bootstraps; the golden main carries both.
func TestBootstrapLecturesLogin(t *testing.T) {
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
		if c.File == "cmd/lectures/main.go" && strings.Contains(c.Pattern, "/login") {
			sites = append(sites, Site{C: c, Key: "login"})
		}
	}
	if len(sites) != 2 {
		t.Fatalf("got %d login candidates in main.go, want 2: %+v", len(sites), sites)
	}
	src := mustRead(t, filepath.Join(dir, "cmd", "lectures", "main.go"))
	gated, err := GateFile(src, sites, "example.com/lectures/internal/flags",
		pkgOf(mod, "cmd/lectures/main.go"))
	if err != nil {
		t.Fatalf("GateFile: %v", err)
	}
	got, err := BootstrapMain(gated, "example.com/lectures/internal/flags",
		pkgOf(mod, "cmd/lectures/main.go"))
	if err != nil {
		t.Fatalf("BootstrapMain: %v", err)
	}
	want := mustRead(t, filepath.Join(repoRoot, "tests", "golden", "lectures-login",
		"cmd", "lectures", "main.go"))
	checkGolden(t, got, want)
}

// TestBootstrapIdempotent: a file without func main, and a main that
// already calls flags.Setup(), are both returned unchanged.
func TestBootstrapIdempotent(t *testing.T) {
	already := []byte(`package main

import (
	"example.com/t/internal/flags"
)

func main() {
	flags.Setup()
}
`)
	got, err := BootstrapMain(already, "example.com/t/internal/flags", Pkg{})
	if err != nil {
		t.Fatalf("BootstrapMain: %v", err)
	}
	if string(got) != string(already) {
		t.Errorf("idempotent file changed:\n%s", got)
	}

	noMain := []byte("package lib\n\nfunc Run() {}\n")
	got, err = BootstrapMain(noMain, "example.com/t/internal/flags", Pkg{})
	if err != nil {
		t.Fatalf("BootstrapMain: %v", err)
	}
	if string(got) != string(noMain) {
		t.Errorf("file without main changed:\n%s", got)
	}
}
