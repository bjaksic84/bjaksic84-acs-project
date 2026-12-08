package cli

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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

// shopModule copies the shop fixture into a fresh directory and runs init
// and propose --no-llm on it, so apply has proposals to work from.
func shopModule(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	copyTree(t, "../../../tests/fixtures/shop", dir)
	for _, args := range [][]string{
		{"init", "--dir", dir},
		{"propose", "--dir", dir, "--no-llm"},
	} {
		code, out, errOut := capture(t, args)
		if code != ExitOK {
			t.Fatalf("%s: code = %d, stdout %q, stderr %q", args[0], code, out, errOut)
		}
	}
	return dir
}

// cmpGofmt reports whether the two files hold the same Go source, compared
// after gofmt so whitespace differences do not matter.
func cmpGofmt(a, b string) error {
	da, err := os.ReadFile(a)
	if err != nil {
		return err
	}
	db, err := os.ReadFile(b)
	if err != nil {
		return err
	}
	fa, err := format.Source(da)
	if err != nil {
		return fmt.Errorf("format %s: %w", a, err)
	}
	fb, err := format.Source(db)
	if err != nil {
		return fmt.Errorf("format %s: %w", b, err)
	}
	if !bytes.Equal(fa, fb) {
		return fmt.Errorf("%s and %s differ:\n--- got ---\n%s\n--- want ---\n%s", a, b, fa, fb)
	}
	return nil
}

// TestApplyGateStep4: apply admin gates the two /admin routes of the shop
// (step 4 of spec 6.5) and still stops before step 5, so main.go is
// untouched.
func TestApplyGateStep4(t *testing.T) {
	dir := shopModule(t)
	code, out, errOut := capture(t, []string{"apply", "--dir", dir, "--no-commit", "admin"})
	if code != ExitFail {
		t.Fatalf("code = %d, want %d (stdout %q, stderr %q)", code, ExitFail, out, errOut)
	}
	if !strings.Contains(errOut, "apply is not implemented yet") {
		t.Fatalf("stderr = %q, want the not-implemented stop", errOut)
	}
	gated := strings.Index(out, "gated admin: 2 routes")
	gen := strings.Index(out, "generated internal/flags (flags.go, setup.go)")
	if gated < 0 || gen < 0 || gated > gen {
		t.Fatalf("stdout = %q, want the gated line before the generated line", out)
	}
	for _, line := range []string{
		"  internal/web/routes.go:12  GET /admin/orders",
		"  internal/web/routes.go:13  POST /admin/orders/{id}/refund",
	} {
		if !strings.Contains(out, line) {
			t.Errorf("stdout = %q, want it to contain %q", out, line)
		}
	}
	if err := cmpGofmt(filepath.Join(dir, "internal/web/routes.go"),
		"../../../tests/golden/shop-admin/internal/web/routes.go"); err != nil {
		t.Fatal(err)
	}
	if err := cmpGofmt(filepath.Join(dir, "cmd/shop/main.go"),
		"../../../tests/fixtures/shop/cmd/shop/main.go"); err != nil {
		t.Fatalf("main.go changed though step 5 is not in yet: %v", err)
	}
}
