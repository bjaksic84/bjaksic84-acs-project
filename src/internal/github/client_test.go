package github

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClient(t *testing.T) {
	tok := "ghp_test_token_abc"

	t.Run("DefaultBranch", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet || r.URL.Path != "/repos/octo/shop" {
				t.Errorf("request = %s %s", r.Method, r.URL.Path)
			}
			if got := r.Header.Get("Authorization"); got != "Bearer "+tok {
				t.Errorf("Authorization = %q", got)
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"default_branch":"main"}`))
		}))
		defer srv.Close()

		c := New(tok, srv.URL)
		branch, err := c.DefaultBranch("octo", "shop")
		if err != nil {
			t.Fatalf("DefaultBranch: %v", err)
		}
		if branch != "main" {
			t.Errorf("branch = %q, want main", branch)
		}
	})

	t.Run("CreatePull", func(t *testing.T) {
		var got map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost || r.URL.Path != "/repos/octo/shop/pulls" {
				t.Errorf("request = %s %s", r.Method, r.URL.Path)
			}
			if gotAuth := r.Header.Get("Authorization"); gotAuth != "Bearer "+tok {
				t.Errorf("Authorization = %q", gotAuth)
			}
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Fatalf("decoding body: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			w.Write([]byte(`{"html_url":"https://github.com/octo/shop/pull/12"}`))
		}))
		defer srv.Close()

		c := New(tok, srv.URL)
		url, err := c.CreatePull("octo", "shop", "feat: add flags", "flagwire/admin", "main", "body", false)
		if err != nil {
			t.Fatalf("CreatePull: %v", err)
		}
		if url != "https://github.com/octo/shop/pull/12" {
			t.Errorf("url = %q", url)
		}
		if got["title"] != "feat: add flags" || got["head"] != "flagwire/admin" ||
			got["base"] != "main" || got["body"] != "body" {
			t.Errorf("payload fields wrong: %v", got)
		}
		draft, ok := got["draft"]
		if !ok || draft != false {
			t.Errorf("draft = %v (present: %v), want false", draft, ok)
		}
	})

	t.Run("CreatePull error carries the API message, never the token", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte(`{"message":"Validation Failed","errors":[{"message":"base branch not found"}]}`))
		}))
		defer srv.Close()

		c := New(tok, srv.URL)
		_, err := c.CreatePull("octo", "shop", "t", "flagwire/admin", "main", "b", false)
		if err == nil {
			t.Fatal("want an error")
		}
		for _, want := range []string{"422", "Validation Failed", "base branch not found"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q lacks %q", err, want)
			}
		}
		if strings.Contains(err.Error(), tok) {
			t.Errorf("error %q contains the token", err)
		}
	})
}
