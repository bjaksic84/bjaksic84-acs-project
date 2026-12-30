package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestChat covers Chat against an httptest server: the request path and
// body, the Authorization header, and the error shapes (spec 7.3).
func TestChat(t *testing.T) {
	req := Request{
		Model:       "m1",
		Temperature: 0,
		Messages: []Message{
			{Role: "system", Content: "sys"},
			{Role: "user", Content: "usr"},
		},
		ResponseFormat: json.RawMessage(`{"type":"json_schema"}`),
	}

	tests := []struct {
		name     string
		baseURL  func(url string) string // the server's URL, per case
		key      string
		status   int
		reply    []byte
		wantErr  bool     // an error is expected
		wantSubs []string // substrings the error must contain
		noKeyIn  bool     // the key must not appear in the error
	}{
		{
			name:    "ok with trailing slash and key",
			baseURL: func(u string) string { return u + "/" },
			key:     "k123",
			status:  200,
			reply:   []byte(`{"choices":[{"message":{"role":"assistant","content":"hi"}}]}`),
		},
		{
			name:    "ok without key",
			baseURL: func(u string) string { return u },
			key:     "",
			status:  200,
			reply:   []byte(`{"choices":[{"message":{"role":"assistant","content":"hi"}}]}`),
		},
		{
			name:     "401 with an error message",
			baseURL:  func(u string) string { return u },
			key:      "k123",
			status:   401,
			reply:    []byte(`{"error": {"message": "bad key"}}`),
			wantErr:  true,
			wantSubs: []string{"401", "bad key"},
			noKeyIn:  true,
		},
		{
			name:    "200 with an HTML reply",
			baseURL: func(u string) string { return u },
			key:     "k123",
			status:  200,
			reply:   []byte(`<html><body>nope</body></html>`),
			wantErr: true,
			noKeyIn: true,
		},
		{
			name:    "200 with an empty object",
			baseURL: func(u string) string { return u },
			key:     "k123",
			status:  200,
			reply:   []byte(`{}`),
			wantErr: true,
			noKeyIn: true,
		},
		{
			name:     "LM Studio's wrong path: 200 with an error string",
			baseURL:  func(u string) string { return u },
			key:      "k123",
			status:   200,
			reply:    []byte(`{"error":"Unexpected endpoint or method. (POST /chat/completions)"}`),
			wantErr:  true,
			wantSubs: []string{"Unexpected endpoint or method. (POST /chat/completions)"},
		},
		{
			name:     "an error string over two lines that repeats the key",
			baseURL:  func(u string) string { return u },
			key:      "k123",
			status:   400,
			reply:    []byte(`{"error":"no model for k123\nload one"}`),
			wantErr:  true,
			wantSubs: []string{"HTTP 400: no model for *** load one"},
			noKeyIn:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotPath string
			var gotHeader http.Header
			var gotBody []byte
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				gotHeader = r.Header.Clone()
				gotBody, _ = io.ReadAll(r.Body)
				w.WriteHeader(tc.status)
				w.Write(tc.reply)
			}))
			defer server.Close()

			content, err := Chat(context.Background(), tc.baseURL(server.URL), tc.key, req)

			if tc.wantErr {
				if err == nil {
					t.Fatalf("want an error, got content %q", content)
				}
				for _, sub := range tc.wantSubs {
					if !strings.Contains(err.Error(), sub) {
						t.Errorf("error %q does not contain %q", err, sub)
					}
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.noKeyIn && tc.key != "" && err != nil && strings.Contains(err.Error(), tc.key) {
				t.Errorf("error %q contains the key", err)
			}

			if gotPath != "/chat/completions" {
				t.Errorf("path = %q, want /chat/completions", gotPath)
			}
			if got := gotHeader.Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			if tc.key != "" {
				if got := gotHeader.Get("Authorization"); got != "Bearer "+tc.key {
					t.Errorf("Authorization = %q, want %q", got, "Bearer "+tc.key)
				}
			} else if got := gotHeader.Get("Authorization"); got != "" {
				t.Errorf("Authorization = %q, want no header", got)
			}
			var parsed map[string]any
			if err := json.Unmarshal(gotBody, &parsed); err != nil {
				t.Fatalf("request body is not JSON: %v", err)
			}
			if got := parsed["model"]; got != "m1" {
				t.Errorf("model = %v, want m1", got)
			}
			if got, ok := parsed["temperature"].(float64); !ok || got != 0 {
				t.Errorf("temperature = %v, want 0", parsed["temperature"])
			}
			msgs, ok := parsed["messages"].([]any)
			if !ok || len(msgs) != 2 {
				t.Fatalf("messages = %v, want two messages", parsed["messages"])
			}
			first := msgs[0].(map[string]any)
			if first["role"] != "system" || first["content"] != "sys" {
				t.Errorf("first message = %v, want system/sys", first)
			}
			if _, ok := parsed["response_format"]; !ok {
				t.Error("response_format missing from the body")
			}
			if !tc.wantErr && content != "hi" {
				t.Errorf("content = %q, want hi", content)
			}
		})
	}
}

// TestChatNoURLInErrors: a request that can't be sent says why, without the
// base URL and the password in it.
func TestChatNoURLInErrors(t *testing.T) {
	cases := []struct{ name, baseURL, want string }{
		{"nothing listens", "http://me:s3cret@127.0.0.1:1/v1", "connection refused"},
		{"a bad port", "http://me:s3cret@127.0.0.1:x/v1", "the base URL isn't a valid URL"},
		{"a password with a bad escape", "http://me:s3cret%zz@127.0.0.1/v1", "the base URL isn't a valid URL"},
		{"no scheme", "me:s3cret@127.0.0.1:1/v1", "unsupported protocol scheme"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Chat(context.Background(), tc.baseURL, "", Request{})
			if err == nil {
				t.Fatal("want an error")
			}
			if !strings.Contains(err.Error(), tc.want) || strings.Contains(err.Error(), "s3cret") || strings.Contains(err.Error(), "/v1") {
				t.Errorf("error = %q, want %q and no URL", err, tc.want)
			}
		})
	}
}

func TestPrintableURL(t *testing.T) {
	cases := []struct{ in, want string }{
		{"http://127.0.0.1:1234/v1/", "http://127.0.0.1:1234/v1/"},
		{"https://me:s3cret@host/v1", "https://host/v1"},
		{"https://me:s3@cret%zz@host/v1", "https://host/v1"},
		{"me:s3cret@host:1234/v1", "host:1234/v1"},
		{"host:1234/v1", "host:1234/v1"},
	}
	for _, tc := range cases {
		if got := PrintableURL(tc.in); got != tc.want {
			t.Errorf("PrintableURL(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
