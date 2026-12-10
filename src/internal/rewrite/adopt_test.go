package rewrite

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// adoptFixture runs scan on the fixture module and adopts the env toggle
// name's reads in file, the reads coming from scan as adopt will get them
// (PLAN S9a).
func adoptFixture(t *testing.T, fixture, file, name, key, flagsPath string) ([]byte, []AdoptRead) {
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
	reads := adoptReads(doc, file, map[string]string{name: key})
	if len(reads) == 0 {
		t.Fatalf("no reads of %s in %s", name, file)
	}
	src := mustRead(t, filepath.Join(dir, file))
	got, skipped, err := AdoptFile(src, reads, flagsPath, pkgOf(mod, file))
	if err != nil {
		t.Fatalf("AdoptFile: %v", err)
	}
	return got, skipped
}

// TestAdoptShopRecommendations adopts the shape A comparison of the shop
// fixture's config.go under key recommendations (PLAN S9a).
func TestAdoptShopRecommendations(t *testing.T) {
	got, skipped := adoptFixture(t, "shop", "internal/config/config.go",
		"FEATURE_RECOMMENDATIONS", "recommendations",
		"example.com/shop/internal/flags")
	if len(skipped) != 0 {
		t.Errorf("expected no skipped reads, got %v", skipped)
	}
	want := mustRead(t, filepath.Join(repoRoot, "tests", "golden",
		"shop-recommendations", "internal", "config", "config.go"))
	checkGolden(t, got, want)
}

// TestAdoptShopBetaCheckout adopts the shape B ParseBool read of the same
// file under key beta-checkout; the inserted statement goes after the
// `if err != nil` block (PLAN S9a).
func TestAdoptShopBetaCheckout(t *testing.T) {
	got, skipped := adoptFixture(t, "shop", "internal/config/config.go",
		"SHOP_BETA_CHECKOUT", "beta-checkout",
		"example.com/shop/internal/flags")
	if len(skipped) != 0 {
		t.Errorf("expected no skipped reads, got %v", skipped)
	}
	want := mustRead(t, filepath.Join(repoRoot, "tests", "golden",
		"shop-beta-checkout", "internal", "config", "config.go"))
	checkGolden(t, got, want)
}

// TestAdoptShapes covers what the goldens lack: C from a *http.Request
// parameter r and from a context.Context parameter ctx, shape A with !=,
// shape B with no if err after the assignment, and an unsupported read
// reported and left alone (PLAN S9a).
func TestAdoptShapes(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		toggle    string
		key       string
		want      []string
		unchanged bool
		skipped   int
	}{
		{
			name: "r.Context() from *http.Request parameter",
			src: `package main

import (
	"net/http"
	"os"
)

func beta(w http.ResponseWriter, r *http.Request) {
	if os.Getenv("FEATURE_R") == "true" {
		w.WriteHeader(http.StatusNoContent)
	}
}

func main() {}
`,
			toggle: "FEATURE_R",
			key:    "feature-r",
			want: []string{
				`if flags.Enabled(r.Context(), flags.FeatureR, os.Getenv("FEATURE_R") == "true") {`,
			},
		},
		{
			name: "ctx from context.Context parameter",
			src: `package main

import (
	"context"
	"os"
)

func run(ctx context.Context) {
	if os.Getenv("FEATURE_C") == "true" {
	}
}

func main() {
	run(context.Background())
}
`,
			toggle: "FEATURE_C",
			key:    "feature-c",
			want: []string{
				`if flags.Enabled(ctx, flags.FeatureC, os.Getenv("FEATURE_C") == "true") {`,
			},
		},
		{
			name: "shape A with !=",
			src: `package main

import "os"

func main() {
	if os.Getenv("FEATURE_N") != "1" {
		_ = 1
	}
}
`,
			toggle: "FEATURE_N",
			key:    "feature-n",
			want: []string{
				`"context"`,
				`if flags.Enabled(context.Background(), flags.FeatureN, os.Getenv("FEATURE_N") != "1") {`,
			},
		},
		{
			name: "shape B with no if err after",
			src: `package main

import (
	"os"
	"strconv"
)

func main() {
	v, err := strconv.ParseBool(os.Getenv("FEATURE_B"))
	_ = err
	if v {
		_ = 2
	}
}
`,
			toggle: "FEATURE_B",
			key:    "feature-b",
			want: []string{
				`v, err := strconv.ParseBool(os.Getenv("FEATURE_B"))`,
				`v = flags.Enabled(context.Background(), flags.FeatureB, v)`,
			},
		},
		{
			name: "unsupported if-short read is reported and left alone",
			src: `package main

import "os"

func main() {
	if v := os.Getenv("FEATURE_U"); v == "1" {
		_ = v
	}
}
`,
			toggle:    "FEATURE_U",
			key:       "feature-u",
			unchanged: true,
			skipped:   1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := writeModule(t, map[string]string{
				"go.mod":  "module example.com/t\n\ngo 1.24\n",
				"main.go": tt.src,
			})
			mod, err := load.Load(root)
			if err != nil {
				t.Fatalf("load.Load: %v", err)
			}
			doc, err := scan.BuildDoc(root, mod)
			if err != nil {
				t.Fatalf("scan.BuildDoc: %v", err)
			}
			reads := adoptReads(doc, "main.go", map[string]string{tt.toggle: tt.key})
			if len(reads) == 0 {
				t.Fatalf("no reads of %s", tt.toggle)
			}
			got, skipped, err := AdoptFile([]byte(tt.src), reads,
				"example.com/t/internal/flags", pkgOf(mod, "main.go"))
			if err != nil {
				t.Fatalf("AdoptFile: %v", err)
			}
			if len(skipped) != tt.skipped {
				t.Errorf("skipped = %d, want %d", len(skipped), tt.skipped)
			}
			g, err := normalizeGo(got)
			if err != nil {
				t.Fatalf("normalize: %v", err)
			}
			if tt.unchanged {
				in, err := normalizeGo([]byte(tt.src))
				if err != nil {
					t.Fatalf("normalize input: %v", err)
				}
				if g != in {
					t.Errorf("file must be left alone:\n%s", diffStrings(g, in))
				}
			}
			for _, line := range tt.want {
				if !strings.Contains(g, line) {
					t.Errorf("adopted file missing %q:\n%s", line, g)
				}
			}
		})
	}
}

// adoptReads gives AdoptFile the reads in file of the toggles keys names,
// with their keys, as the adopt command gets them from scan.
func adoptReads(doc scan.ScanDoc, file string, keys map[string]string) []AdoptRead {
	var reads []AdoptRead
	for _, tg := range doc.Toggles {
		key, ok := keys[tg.Name]
		if !ok {
			continue
		}
		for _, r := range tg.Reads {
			if r.File == file {
				reads = append(reads, AdoptRead{Name: tg.Name, Key: key, Read: r})
			}
		}
	}
	return reads
}
