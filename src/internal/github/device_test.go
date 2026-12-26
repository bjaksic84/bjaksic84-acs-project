package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestDeviceFlow drives PollToken against a fake OAuth server with the
// package sleep recorded, covering the spec 7.4 wait rules: a poll every
// interval seconds, the first included, +5 seconds on slow_down, an error
// with its error_description, and expires_in counted without a clock.
func TestDeviceFlow(t *testing.T) {
	standard := map[string]any{
		"device_code":      "dc-123",
		"user_code":        "WDJB-MJHT",
		"verification_uri": "https://github.com/login/device",
		"expires_in":       900,
		"interval":         1,
	}
	cases := []struct {
		name      string
		code      map[string]any
		polls     []map[string]any
		wantToken string
		wantErr   string
		wantWaits []time.Duration
	}{
		{
			name: "pending, then slow_down, then a token",
			code: standard,
			polls: []map[string]any{
				{"error": "authorization_pending"},
				{"error": "slow_down"},
				{"access_token": "gho_t"},
			},
			wantToken: "gho_t",
			wantWaits: []time.Duration{time.Second, time.Second, 6 * time.Second},
		},
		{
			name: "access_denied ends with its description",
			code: standard,
			polls: []map[string]any{
				{"error": "access_denied", "error_description": "Access to the resource was denied."},
			},
			wantErr:   "Access to the resource was denied.",
			wantWaits: []time.Duration{time.Second},
		},
		{
			name: "expired_token ends with its description",
			code: standard,
			polls: []map[string]any{
				{"error": "expired_token", "error_description": "The device code has expired."},
			},
			wantErr:   "The device code has expired.",
			wantWaits: []time.Duration{time.Second},
		},
		{
			name: "reaching expires_in without a token",
			code: map[string]any{"device_code": "dc-123", "expires_in": 3, "interval": 1},
			polls: []map[string]any{
				{"error": "authorization_pending"},
				{"error": "authorization_pending"},
			},
			wantErr:   "device code expired",
			wantWaits: []time.Duration{time.Second, time.Second, time.Second},
		},
		{
			name: "device flow disabled by the app",
			code: standard,
			polls: []map[string]any{
				{"error": "device_flow_disabled", "error_description": "device_flow_disabled"},
			},
			wantErr:   "device_flow_disabled",
			wantWaits: []time.Duration{time.Second},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var waits []time.Duration
			oldSleep := sleep
			sleep = func(d time.Duration) { waits = append(waits, d) }
			t.Cleanup(func() { sleep = oldSleep })

			polls := 0
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.Header.Get("Accept") != "application/json" {
					t.Errorf("Accept header %q, want application/json", r.Header.Get("Accept"))
				}
				if err := r.ParseForm(); err != nil {
					t.Errorf("parsing the form: %v", err)
					return
				}
				switch r.URL.Path {
				case "/login/device/code":
					if r.Form.Get("client_id") != "cid" || r.Form.Get("scope") != "repo" {
						t.Errorf("device code form %v, want client_id=cid scope=repo", r.Form)
					}
					writeJSON(t, w, tc.code)
				case "/login/oauth/access_token":
					wantDC := fmt.Sprintf("%v", tc.code["device_code"])
					gt := "urn:ietf:params:oauth:grant-type:device_code"
					if r.Form.Get("client_id") != "cid" || r.Form.Get("device_code") != wantDC || r.Form.Get("grant_type") != gt {
						t.Errorf("poll form %v, want client_id=cid device_code=%s grant_type=%s", r.Form, wantDC, gt)
					}
					if polls >= len(tc.polls) {
						t.Errorf("poll %d, want at most %d", polls+1, len(tc.polls))
						return
					}
					writeJSON(t, w, tc.polls[polls])
					polls++
				default:
					t.Errorf("unexpected path %s", r.URL.Path)
				}
			}))
			defer srv.Close()

			dc, err := RequestDeviceCode(srv.URL, "cid")
			if err != nil {
				t.Fatalf("RequestDeviceCode: %v", err)
			}
			if tc.name == "pending, then slow_down, then a token" {
				if dc.DeviceCode != "dc-123" || dc.UserCode != "WDJB-MJHT" || dc.VerificationURI != "https://github.com/login/device" || dc.ExpiresIn != 900 || dc.Interval != 1 {
					t.Fatalf("device code %+#v", dc)
				}
			}
			token, err := PollToken(srv.URL, "cid", dc)
			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr {
					t.Fatalf("PollToken error %v, want %q", err, tc.wantErr)
				}
			} else if err != nil {
				t.Fatalf("PollToken: %v", err)
			} else if token != tc.wantToken {
				t.Fatalf("token %q, want %q", token, tc.wantToken)
			}
			if len(waits) != len(tc.wantWaits) {
				t.Fatalf("waits %v, want %v", waits, tc.wantWaits)
			}
			for i, w := range waits {
				if w != tc.wantWaits[i] {
					t.Fatalf("wait %d %v, want %v", i, w, tc.wantWaits[i])
				}
			}
		})
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, v any) {
	t.Helper()
	if err := json.NewEncoder(w).Encode(v); err != nil {
		t.Errorf("writing the fake answer: %v", err)
	}
}
