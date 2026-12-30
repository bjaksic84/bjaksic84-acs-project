package scan

import (
	"reflect"
	"testing"
)

func TestSlug(t *testing.T) {
	cases := []struct{ in, want string }{
		{"admin", "admin"},
		{"shopBetaCheckout", "shop-beta-checkout"},
		{"SHOPBetaCheckout", "shopbeta-checkout"},
		{"shop_beta_checkout", "shop-beta-checkout"},
		{"RECOMMENDATIONS", "recommendations"},
		{"cartV2", "cart-v2"},
		{"cart_v2", "cart-v2"},
		{"cart-V2", "cart-v2"},
		{"user_ID", "user-id"},
		{"v2", "v2"},
		{"a", "a"},
		{"A", "a"},
		{"", ""},
		{"---", ""},
		{"-a-", "a"},
		{"a--b", "a-b"},
		{"a b", "a-b"},
		{"a.b", "a-b"},
		{"user2factor", "user2factor"},
	}
	for _, c := range cases {
		if got := Slug(c.in); got != c.want {
			t.Errorf("Slug(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestCleanToggleName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"FEATURE_RECOMMENDATIONS", "RECOMMENDATIONS"},
		{"ENABLE_NEW_UI", "NEW_UI"},
		{"FF_DARK_MODE", "DARK_MODE"},
		{"FLAG_BETA_CHECKOUT", "BETA_CHECKOUT"},
		{"NEW_FEATURE_ENABLED", "NEW_FEATURE"},
		{"DARK_MODE_ENABLE", "DARK_MODE"},
		{"SHOP_ADDR", "SHOP_ADDR"},
		{"FEATURE_X_ENABLED", "X"},
		{"ENABLED", "ENABLED"},
	}
	for _, c := range cases {
		if got := cleanToggleName(c.in); got != c.want {
			t.Errorf("cleanToggleName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestToggleKey(t *testing.T) {
	cases := []struct{ in, want string }{
		{"FEATURE_RECOMMENDATIONS", "recommendations"},
		{"ENABLE_NEW_UI", "new-ui"},
		{"FF_DARK_MODE", "dark-mode"},
		{"FLAG_BETA_CHECKOUT", "beta-checkout"},
		{"NEW_FEATURE_ENABLED", "new-feature"},
		{"DARK_MODE_ENABLE", "dark-mode"},
		{"SHOP_ADDR", "shop-addr"},
		{"FEATURE_X_ENABLED", "x"},
	}
	for _, c := range cases {
		if got := ToggleKey(c.in); got != c.want {
			t.Errorf("ToggleKey(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestFirstSegment(t *testing.T) {
	cases := []struct{ in, want string }{
		{"/admin/orders", "admin"},
		{"/admin", "admin"},
		{"/{$}", "{$}"},
		{"/static/", "static"},
		{"/", ""},
		{"", ""},
		{"//x", "x"},
	}
	for _, c := range cases {
		if got := firstSegment(c.in); got != c.want {
			t.Errorf("firstSegment(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestProposeHeuristic(t *testing.T) {
	doc := ScanDoc{
		Candidates: []Candidate{
			{ID: "route:GET /admin/orders", Kind: "route", Path: "/admin/orders"},
			{ID: "route:POST /admin/orders", Kind: "route", Path: "/admin/orders"},
			{ID: "route:GET /{$}", Kind: "route", Path: "/{$}"},
			{ID: "route:GET /static/", Kind: "route", Path: "/static/"},
			{ID: "route:GET /cart", Kind: "route", Path: "/cart"},
			{ID: "route:GET /shopCartItems", Kind: "route", Path: "/shopCartItems"},
		},
		Toggles: []Toggle{
			{ID: "env:FEATURE_RECOMMENDATIONS", Kind: "env", Name: "FEATURE_RECOMMENDATIONS", Boolean: true},
			{ID: "env:SHOP_ADDR", Kind: "env", Name: "SHOP_ADDR", Boolean: false},
			{ID: "env:SHOP_BETA_CHECKOUT", Kind: "env", Name: "SHOP_BETA_CHECKOUT", Boolean: true},
			{ID: "env:CART_FEATURE_ENABLED", Kind: "env", Name: "CART_FEATURE_ENABLED", Boolean: true},
		},
	}
	got := ProposeHeuristic(doc)
	want := ProposalsDoc{
		Schema: "flagwire.proposals/v1",
		Source: "heuristic",
		Features: []Feature{
			{
				Key:         "admin",
				Description: "Routes under /admin (2 routes)",
				Candidates:  []string{"route:GET /admin/orders", "route:POST /admin/orders"},
				Toggles:     []string{},
			},
			{
				Key:         "cart",
				Description: "Routes under /cart (1 route)",
				Candidates:  []string{"route:GET /cart"},
				Toggles:     []string{},
			},
			{
				Key:         "cart-feature",
				Description: "Existing toggle CART_FEATURE_ENABLED",
				Candidates:  []string{},
				Toggles:     []string{"env:CART_FEATURE_ENABLED"},
			},
			{
				Key:         "recommendations",
				Description: "Existing toggle FEATURE_RECOMMENDATIONS",
				Candidates:  []string{},
				Toggles:     []string{"env:FEATURE_RECOMMENDATIONS"},
			},
			{
				Key:         "shop-beta-checkout",
				Description: "Existing toggle SHOP_BETA_CHECKOUT",
				Candidates:  []string{},
				Toggles:     []string{"env:SHOP_BETA_CHECKOUT"},
			},
			{
				Key:         "shop-cart-items",
				Description: "Routes under /shopCartItems (1 route)",
				Candidates:  []string{"route:GET /shopCartItems"},
				Toggles:     []string{},
			},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ProposeHeuristic = %+v, want %+v", got, want)
	}
	if got.Features == nil || got.Features[0].Toggles == nil || got.Features[1].Candidates == nil {
		t.Fatalf("features or their arrays are nil; JSON would print null, not []")
	}
}

// TestProposeJobs: named jobs become features keyed by the slug of their
// target's last part (spec 6.4, rule 2), anonymous jobs are left out, and
// the jobs part of a description counts them (rule 5).
func TestProposeJobs(t *testing.T) {
	doc := ScanDoc{
		Candidates: []Candidate{
			{ID: "job:main.tick", Kind: "job", Target: "main.tick", Anonymous: false},
			{ID: "job:main.tick#2", Kind: "job", Target: "main.tick", Anonymous: false},
			{ID: "job:web.admin", Kind: "job", Target: "web.admin", Anonymous: false},
			{ID: "job:main.main.func1", Kind: "job", Target: "main.main.func1", Anonymous: true},
			{ID: "route:GET /admin/x", Kind: "route", Pattern: "/admin/x", Path: "/admin/x"},
		},
		Toggles: []Toggle{
			{ID: "env:FEATURE_ADMIN", Kind: "env", Name: "FEATURE_ADMIN", Boolean: true},
		},
	}
	got := ProposeHeuristic(doc)
	want := ProposalsDoc{
		Schema: "flagwire.proposals/v1",
		Source: "heuristic",
		Features: []Feature{
			{
				Key:         "admin",
				Description: "Routes under /admin (1 route); Background job web.admin; Existing toggle FEATURE_ADMIN",
				Candidates:  []string{"job:web.admin", "route:GET /admin/x"},
				Toggles:     []string{"env:FEATURE_ADMIN"},
			},
			{
				Key:         "tick",
				Description: "2 background jobs",
				Candidates:  []string{"job:main.tick", "job:main.tick#2"},
				Toggles:     []string{},
			},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ProposeHeuristic = %+v, want %+v", got, want)
	}
	if got := Describe([]string{"/a"}, []string{"main.tick"}, nil); got != "Routes under /a (1 route); Background job main.tick" {
		t.Errorf("Describe = %q, want %q", got, "Routes under /a (1 route); Background job main.tick")
	}
}

func TestProposeHeuristicEmptyKeys(t *testing.T) {
	doc := ScanDoc{
		Candidates: []Candidate{
			{ID: "route:GET /_/x", Kind: "route", Path: "/_/x"},
			{ID: "job:main.__", Kind: "job", Target: "main.__"},
			{ID: "route:GET /__", Kind: "route", Path: "/__"},
			{ID: "route:GET /admin/orders", Kind: "route", Path: "/admin/orders"},
		},
		Toggles: []Toggle{
			{ID: "env:FF_", Kind: "env", Name: "FF_", Boolean: true},
			{ID: "env:FEATURE_", Kind: "env", Name: "FEATURE_", Boolean: true},
			{ID: "env:SHOP_ADDR", Kind: "env", Name: "SHOP_ADDR", Boolean: true},
		},
	}
	got := ProposeHeuristic(doc)
	want := ProposalsDoc{
		Schema: "flagwire.proposals/v1",
		Source: "heuristic",
		Features: []Feature{
			{
				Key:         "admin",
				Description: "Routes under /admin (1 route)",
				Candidates:  []string{"route:GET /admin/orders"},
				Toggles:     []string{},
			},
			{
				Key:         "shop-addr",
				Description: "Existing toggle SHOP_ADDR",
				Candidates:  []string{},
				Toggles:     []string{"env:SHOP_ADDR"},
			},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ProposeHeuristic = %+v, want %+v", got, want)
	}
}
