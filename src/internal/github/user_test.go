package github

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUser(t *testing.T) {
	tok := "ghp_test_token_abc"

	t.Run("returns the login", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet || r.URL.Path != "/user" {
				t.Errorf("request = %s %s", r.Method, r.URL.Path)
			}
			if got := r.Header.Get("Authorization"); got != "Bearer "+tok {
				t.Errorf("Authorization = %q", got)
			}
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"login":"octo"}`))
		}))
		defer srv.Close()

		c := New(tok, srv.URL)
		login, err := c.User()
		if err != nil {
			t.Fatalf("User: %v", err)
		}
		if login != "octo" {
			t.Errorf("login = %q, want octo", login)
		}
	})

	t.Run("401 is ErrUnauthorized", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"message":"Bad credentials"}`))
		}))
		defer srv.Close()

		c := New("ghp_wrong", srv.URL)
		_, err := c.User()
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("User err = %v, want ErrUnauthorized", err)
		}
		if err.Error() != "github rejected the token" {
			t.Errorf("ErrUnauthorized text = %q", err.Error())
		}
		if strings.Contains(err.Error(), "ghp_wrong") {
			t.Errorf("error %q contains the token", err)
		}
	})

	t.Run("other failures keep the apiError text", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnprocessableEntity)
			w.Write([]byte(`{"message":"Validation Failed"}`))
		}))
		defer srv.Close()

		c := New(tok, srv.URL)
		_, err := c.User()
		if err == nil || errors.Is(err, ErrUnauthorized) {
			t.Fatalf("User err = %v, want an apiError", err)
		}
		if !strings.Contains(err.Error(), "422") || !strings.Contains(err.Error(), "Validation Failed") {
			t.Errorf("error %q lacks the API message", err)
		}
	})
}
