package cli

import (
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

func testScanDoc() *scan.ScanDoc {
	return &scan.ScanDoc{Candidates: []scan.Candidate{
		{ID: "route:GET /login", File: "internal/api/routes.go", Line: 40, Path: "/login"},
		{ID: "route:POST /login", File: "internal/api/routes.go", Line: 60, Path: "/login"},
		{ID: "route:GET /home", File: "internal/api/routes.go", Line: 20, Path: "/"},
		{ID: "route:GET /admin", File: "internal/web/admin.go", Line: 15, Path: "/admin"},
	}}
}

// TestBuildApplyJSON covers the --json document apply prints (spec 6.5
// Output): the field order, the per-key sites in file-then-line order,
// empty generated and bootstrap lists as [], and the verified/branch/
// commit members.
func TestBuildApplyJSON(t *testing.T) {
	doc := testScanDoc()
	tests := []struct {
		name      string
		keys      []string
		candIDs   map[string][]string
		generated []string
		bootstrap []string
		verified  bool
		branch    string
		commit    string
		want      string
		wantErr   bool
	}{
		{
			name:      "one key, sites in file-then-line order",
			keys:      []string{"login"},
			candIDs:   map[string][]string{"login": {"route:POST /login", "route:GET /login"}},
			generated: []string{"internal/flags/flags.go", "internal/flags/setup.go"},
			bootstrap: []string{"cmd/lectures/main.go"},
			verified:  true,
			branch:    "flagwire/login",
			commit:    "abc1234",
			want: `{"schema":"flagwire.apply/v1","flags":[{"key":"login","sites":[` +
				`{"id":"route:GET /login","file":"internal/api/routes.go","line":40},` +
				`{"id":"route:POST /login","file":"internal/api/routes.go","line":60}]}],` +
				`"generated":["internal/flags/flags.go","internal/flags/setup.go"],` +
				`"bootstrap":["cmd/lectures/main.go"],"verified":true,` +
				`"branch":"flagwire/login","commit":"abc1234"}`,
		},
		{
			name:      "several keys, in the given order",
			keys:      []string{"admin", "login"},
			candIDs:   map[string][]string{"admin": {"route:GET /admin"}, "login": {"route:GET /login"}},
			generated: []string{"internal/flags/flags.go"},
			verified:  false,
			want: `{"schema":"flagwire.apply/v1","flags":[` +
				`{"key":"admin","sites":[{"id":"route:GET /admin","file":"internal/web/admin.go","line":15}]},` +
				`{"key":"login","sites":[{"id":"route:GET /login","file":"internal/api/routes.go","line":40}]}],` +
				`"generated":["internal/flags/flags.go"],"bootstrap":[],"verified":false,` +
				`"branch":"","commit":""}`,
		},
		{
			name:      "no keys, empty lists",
			keys:      nil,
			candIDs:   map[string][]string{},
			generated: nil,
			bootstrap: nil,
			want:      `{"schema":"flagwire.apply/v1","flags":[],"generated":[],"bootstrap":[],"verified":false,"branch":"","commit":""}`,
		},
		{
			name:    "unknown candidate id is an error",
			keys:    []string{"login"},
			candIDs: map[string][]string{"login": {"route:GET /nope"}},
			wantErr: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := buildApplyJSON(doc, tc.keys, tc.candIDs, tc.generated, tc.bootstrap, tc.verified, tc.branch, tc.commit)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("buildApplyJSON: no error, want one")
				}
				return
			}
			if err != nil {
				t.Fatalf("buildApplyJSON: %v", err)
			}
			if string(got) != tc.want {
				t.Errorf("buildApplyJSON = %s\nwant      %s", got, tc.want)
			}
		})
	}
}
