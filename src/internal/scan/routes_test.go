package scan

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
)

// writeFile writes content to root/rel, creating parent directories.
func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// loadModule writes files to a temp module and loads it with type info.
func loadModule(t *testing.T, files map[string]string) *load.Module {
	t.Helper()
	root := t.TempDir()
	files["go.mod"] = "module example.com/x\n\ngo 1.24\n"
	for rel, content := range files {
		writeFile(t, root, rel, content)
	}
	mod, err := load.Load(root)
	if err != nil {
		t.Fatalf("load.Load: %v", err)
	}
	return mod
}

func TestRouteCandidates(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  []Candidate
	}{
		{
			name: "ServeMux registrations carry full candidate fields",
			files: map[string]string{
				"web/routes.go": `package web

import "net/http"

type Server struct{}

func (s *Server) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /admin/orders", s.adminOrders)
	mux.Handle("POST /cart", http.HandlerFunc(s.cart))
}

func (s *Server) adminOrders(w http.ResponseWriter, r *http.Request) {}

func (s *Server) cart(w http.ResponseWriter, r *http.Request) {}
`,
			},
			want: []Candidate{
				{
					ID: "route:GET /admin/orders", Kind: "route", Pattern: "GET /admin/orders",
					Method: "GET", Path: "/admin/orders", Handler: "s.adminOrders",
					Via: "ServeMux.HandleFunc", File: "web/routes.go", Line: 8,
					Fn: "web.Server.Routes",
				},
				{
					ID: "route:POST /cart", Kind: "route", Pattern: "POST /cart",
					Method: "POST", Path: "/cart", Handler: "http.HandlerFunc(s.cart)",
					Via: "ServeMux.Handle", File: "web/routes.go", Line: 9,
					Fn: "web.Server.Routes",
				},
			},
		},
		{
			name: "duplicate patterns get #2 in file, then line order",
			files: map[string]string{
				"web/a.go": `package web

import "net/http"

func aRoutes(mux *http.ServeMux) {
	var h http.HandlerFunc
	mux.HandleFunc("GET /v", h)
}
`,
				"web/b.go": `package web

import "net/http"

func bRoutes(mux *http.ServeMux) {
	var h http.HandlerFunc
	mux.HandleFunc("GET /v", h)
}
`,
			},
			want: []Candidate{
				{
					ID: "route:GET /v", Kind: "route", Pattern: "GET /v",
					Method: "GET", Path: "/v", Handler: "h", Via: "ServeMux.HandleFunc",
					File: "web/a.go", Line: 7, Fn: "web.aRoutes",
				},
				{
					ID: "route:GET /v#2", Kind: "route", Pattern: "GET /v",
					Method: "GET", Path: "/v", Handler: "h", Via: "ServeMux.HandleFunc",
					File: "web/b.go", Line: 7, Fn: "web.bRoutes",
				},
			},
		},
		{
			name: "wrapper registrars are found by signature, not by name",
			files: map[string]string{
				"web/server.go": `package web

import "net/http"

type Server struct {
	mux *http.ServeMux
}

func New() *Server {
	s := &Server{mux: http.NewServeMux()}
	s.Handle("GET /livez", http.HandlerFunc(livez))
	return s
}

func (s *Server) Handle(pattern string, h http.Handler) {
	s.mux.Handle(pattern, h)
}

func livez(w http.ResponseWriter, r *http.Request) {}
`,
			},
			want: []Candidate{
				{
					ID: "route:GET /livez", Kind: "route", Pattern: "GET /livez",
					Method: "GET", Path: "/livez", Handler: "http.HandlerFunc(livez)",
					Via: "registrar", File: "web/server.go", Line: 11,
					Fn: "web.New",
				},
			},
		},
		{
			name: "net/http package functions are via http.*",
			files: map[string]string{
				"web/routes.go": `package web

import "net/http"

func Register(mux *http.ServeMux) {
	http.HandleFunc("GET /debug/vars", vars)
	mux.Handle("GET /home", http.HandlerFunc(home))
}

func vars(w http.ResponseWriter, r *http.Request) {}

func home(w http.ResponseWriter, r *http.Request) {}
`,
			},
			want: []Candidate{
				{
					ID: "route:GET /debug/vars", Kind: "route", Pattern: "GET /debug/vars",
					Method: "GET", Path: "/debug/vars", Handler: "vars",
					Via: "http.HandleFunc", File: "web/routes.go", Line: 6,
					Fn: "web.Register",
				},
				{
					ID: "route:GET /home", Kind: "route", Pattern: "GET /home",
					Method: "GET", Path: "/home", Handler: "http.HandlerFunc(home)",
					Via: "ServeMux.Handle", File: "web/routes.go", Line: 7,
					Fn: "web.Register",
				},
			},
		},
		{
			name: "unkeyed and keyed route-table entries use the entry's opening brace line",
			files: map[string]string{
				"admin/admin.go": `package admin

import "net/http"

type Route struct {
	Pattern string
	Handler http.Handler
}

func Routes() []Route {
	return []Route{
		{Pattern: "GET /admin/users", Handler: http.HandlerFunc(users)},
		{Pattern: "GET /admin/me", Handler: http.HandlerFunc(me)},
	}
}

var reportRoutes = []Route{
	{Pattern: "GET /reports", Handler: http.HandlerFunc(reports)},
}

func users(w http.ResponseWriter, r *http.Request) {}

func me(w http.ResponseWriter, r *http.Request) {}

func reports(w http.ResponseWriter, r *http.Request) {}
`,
			},
			want: []Candidate{
				{
					ID: "route:GET /admin/me", Kind: "route", Pattern: "GET /admin/me",
					Method: "GET", Path: "/admin/me", Handler: "http.HandlerFunc(me)",
					Via: "route-table", File: "admin/admin.go", Line: 13,
					Fn: "admin.Routes",
				},
				{
					ID: "route:GET /admin/users", Kind: "route", Pattern: "GET /admin/users",
					Method: "GET", Path: "/admin/users", Handler: "http.HandlerFunc(users)",
					Via: "route-table", File: "admin/admin.go", Line: 12,
					Fn: "admin.Routes",
				},
				{
					ID: "route:GET /reports", Kind: "route", Pattern: "GET /reports",
					Method: "GET", Path: "/reports", Handler: "http.HandlerFunc(reports)",
					Via: "route-table", File: "admin/admin.go", Line: 18,
					Fn: "admin.init",
				},
			},
		},
		{
			name: "route-table entries count only for the module's own struct types",
			files: map[string]string{
				"web/server.go": `package web

import "net/http"

type Route struct {
	Pattern string
	Handler http.Handler
}

var table = []struct {
	Pattern string
	Handler http.Handler
}{
	{Pattern: "GET /anon", Handler: http.HandlerFunc(anon)},
}

func New(mux *http.ServeMux) {
	_ = &http.Server{Addr: "/run/app.sock", Handler: mux}
	routes := []Route{{Pattern: "GET /own", Handler: http.HandlerFunc(own)}}
	_ = routes
}

func anon(w http.ResponseWriter, r *http.Request) {}

func own(w http.ResponseWriter, r *http.Request) {}
`,
			},
			want: []Candidate{
				{
					ID: "route:GET /anon", Kind: "route", Pattern: "GET /anon",
					Method: "GET", Path: "/anon", Handler: "http.HandlerFunc(anon)",
					Via: "route-table", File: "web/server.go", Line: 14,
					Fn: "web.init",
				},
				{
					ID: "route:GET /own", Kind: "route", Pattern: "GET /own",
					Method: "GET", Path: "/own", Handler: "http.HandlerFunc(own)",
					Via: "route-table", File: "web/server.go", Line: 19,
					Fn: "web.New",
				},
			},
		},
		{
			name: "skips _test.go, vendor, testdata and generated files",
			files: map[string]string{
				"web/routes_test.go": `package web

import (
	"net/http"
	"testing"
)

func TestRoutes(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /test", func(w http.ResponseWriter, r *http.Request) {})
}
`,
				"vendor/x/y.go": `package x

import "net/http"

func init() {
	http.DefaultServeMux.HandleFunc("GET /vendored", func(w http.ResponseWriter, r *http.Request) {})
}
`,
				"testdata/z.go": `package z

import "net/http"

func init() {
	http.DefaultServeMux.HandleFunc("GET /testdata", func(w http.ResponseWriter, r *http.Request) {})
}
`,
				"web/gen.go": `// Code generated by ent. DO NOT EDIT.

package web

import "net/http"

func routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /gen", func(w http.ResponseWriter, r *http.Request) {})
}
`,
			},
		},
		{
			name: "skips patterns that do not match spec 6.3.2",
			files: map[string]string{
				"web/bad.go": `package web

import "net/http"

var p = "/literal"

func routes(mux *http.ServeMux) {
	var h http.HandlerFunc
	mux.HandleFunc("/a b", h)
	mux.HandleFunc("", h)
	mux.HandleFunc("get /lower", h)
	mux.HandleFunc(p, h)
}
`,
			},
		},
		{
			name: "candidates are sorted by id in byte order",
			files: map[string]string{
				"web/routes.go": `package web

import "net/http"

func routes(mux *http.ServeMux) {
	var h http.HandlerFunc
	mux.HandleFunc("/health", h)
	mux.HandleFunc("/_health", h)
}
`,
			},
			want: []Candidate{
				{
					ID: "route:/_health", Kind: "route", Pattern: "/_health",
					Path: "/_health", Handler: "h", Via: "ServeMux.HandleFunc",
					File: "web/routes.go", Line: 8, Fn: "web.routes",
				},
				{
					ID: "route:/health", Kind: "route", Pattern: "/health",
					Path: "/health", Handler: "h", Via: "ServeMux.HandleFunc",
					File: "web/routes.go", Line: 7, Fn: "web.routes",
				},
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mod := loadModule(t, tc.files)
			got := routeCandidates(mod, nil)
			if len(got) != len(tc.want) {
				t.Fatalf("got %d candidates (%#v), want %d (%#v)", len(got), got, len(tc.want), tc.want)
			}
			for i := range got {
				// The S7b fields (offsets, TakesFunc) are checked by the
				// rewrite tests against golden files, not here.
				got[i].HandlerOff, got[i].HandlerEnd, got[i].TakesFunc = 0, 0, false
				if got[i] != tc.want[i] {
					t.Errorf("candidate %d = %+v, want %+v", i, got[i], tc.want[i])
				}
			}
		})
	}
}
