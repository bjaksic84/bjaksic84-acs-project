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
