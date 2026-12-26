package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"
)

// init keeps every test of this package off the machine's own keychain: pr
// reads it too, CI has none, and a logout would log the owner out.
func init() { keyring.MockInit() }

// setEnv sets a process env var and restores it when the test ends.
func setEnv(t *testing.T, key, val string) {
	t.Helper()
	old, had := os.LookupEnv(key)
	if val == "" {
		os.Unsetenv(key)
	} else {
		os.Setenv(key, val)
	}
	t.Cleanup(func() {
		if had {
			os.Setenv(key, old)
		} else {
			os.Unsetenv(key)
		}
	})
}

// captureIn is capture with stdin set to stdin.
func captureIn(t *testing.T, stdin string, args []string) (code int, stdout, stderr string) {
	t.Helper()
	oldIn, oldOut, oldErr := os.Stdin, os.Stdout, os.Stderr
	rIn, wIn, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	rOut, wOut, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	rErr, wErr, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdin, os.Stdout, os.Stderr = rIn, wOut, wErr
	if stdin != "" {
		if _, err := wIn.Write([]byte(stdin + "\n")); err != nil {
			t.Fatal(err)
		}
	}
	code = Main(args)
	wIn.Close()
	wOut.Close()
	wErr.Close()
	os.Stdin, os.Stdout, os.Stderr = oldIn, oldOut, oldErr
	var bOut, bErr bytes.Buffer
	_, _ = io.Copy(&bOut, rOut)
	_, _ = io.Copy(&bErr, rErr)
	return code, bOut.String(), bErr.String()
}

// fakeUserServer serves GET /user: the tokens "good-token" and "gho_fromgh"
// log in as octo; anything else is rejected with 401 (spec 7.4).
func fakeUserServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/user" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("Authorization") == "Bearer good-token" ||
			r.Header.Get("Authorization") == "Bearer gho_fromgh" {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"login":"octo"}`)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// fakeGh puts a stand-in `gh` script first on PATH.
func fakeGh(t *testing.T, script string) {
	t.Helper()
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	setEnv(t, "PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// authEnv isolates storage and points the API at the fake GitHub.
func authEnv(t *testing.T, api string) {
	t.Helper()
	setEnv(t, "FLAGWIRE_KEYRING", "file")
	setEnv(t, "FLAGWIRE_CONFIG_DIR", t.TempDir())
	setEnv(t, "FLAGWIRE_GITHUB_TOKEN", "")
	if api != "" {
		setEnv(t, "FLAGWIRE_GITHUB_API_URL", api)
	} else {
		setEnv(t, "FLAGWIRE_GITHUB_API_URL", "")
	}
	setEnv(t, "FLAGWIRE_GITHUB_CLIENT_ID", "")
}

func TestRunAuthUsage(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{name: "bare auth", args: []string{"auth"}},
		{name: "login without platform", args: []string{"auth", "login"}},
		{name: "login gitlab", args: []string{"auth", "login", "gitlab"}},
		{name: "unknown subcommand", args: []string{"auth", "dance"}},
		{name: "status with extra arg", args: []string{"auth", "status", "extra"}},
		{name: "logout without platform", args: []string{"auth", "logout"}},
		{name: "logout gitlab", args: []string{"auth", "logout", "gitlab"}},
		{name: "both login flags", args: []string{"auth", "login", "github", "--token-stdin", "--with-gh"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _, _ := capture(t, tc.args)
			if code != ExitUsage {
				t.Fatalf("exit code %d, want %d", code, ExitUsage)
			}
		})
	}
}

func TestRunAuthMissingClientID(t *testing.T) {
	authEnv(t, "")
	oldID := defaultClientID
	defaultClientID = ""
	t.Cleanup(func() { defaultClientID = oldID })
	code, _, stderr := capture(t, []string{"auth", "login", "github"})
	if code != ExitFail {
		t.Fatalf("exit code %d, want %d", code, ExitFail)
	}
	want := "flagwire: no GitHub OAuth client id; set FLAGWIRE_GITHUB_CLIENT_ID, or use --token-stdin or --with-gh\n"
	if stderr != want {
		t.Fatalf("stderr %q, want %q", stderr, want)
	}
}

func TestRunAuthLoginAndStatus(t *testing.T) {
	srv := fakeUserServer(t)
	authEnv(t, srv.URL)

	code, stdout, _ := captureIn(t, "good-token", []string{"auth", "login", "github", "--token-stdin"})
	if code != ExitOK {
		t.Fatalf("login exit code %d, want %d", code, ExitOK)
	}
	if stdout != "logged in to github as octo\n" {
		t.Fatalf("login stdout %q", stdout)
	}
	if containsToken(stdout, "good-token") {
		t.Fatalf("login printed the token: %q", stdout)
	}

	code, stdout, _ = capture(t, []string{"auth", "status"})
	if code != ExitOK {
		t.Fatalf("status exit code %d, want %d", code, ExitOK)
	}
	if stdout != "github: logged in as octo\n" {
		t.Fatalf("status stdout %q", stdout)
	}
}

func containsToken(s, token string) bool {
	return len(s) > 0 && bytes.Contains([]byte(s), []byte(token))
}

func TestRunAuthRejectedTokenNotStored(t *testing.T) {
	srv := fakeUserServer(t)
	authEnv(t, srv.URL)

	if code, _, _ := captureIn(t, "good-token", []string{"auth", "login", "github", "--token-stdin"}); code != ExitOK {
		t.Fatalf("first login exit code %d, want %d", code, ExitOK)
	}

	code, _, stderr := captureIn(t, "bad-token", []string{"auth", "login", "github", "--token-stdin"})
	if code != ExitFail {
		t.Fatalf("rejected login exit code %d, want %d", code, ExitFail)
	}
	if stderr != "flagwire: github rejected the token\n" {
		t.Fatalf("rejected login stderr %q", stderr)
	}

	// The rejected token must not have replaced the stored one.
	code, stdout, _ := capture(t, []string{"auth", "status"})
	if code != ExitOK || stdout != "github: logged in as octo\n" {
		t.Fatalf("status after rejection: code %d, stdout %q", code, stdout)
	}

	// The stored credential still holds the good token.
	dir := os.Getenv("FLAGWIRE_CONFIG_DIR")
	data, err := os.ReadFile(filepath.Join(dir, "credentials.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fc struct {
		GitHub struct {
			Token string `json:"token"`
			Login string `json:"login"`
		} `json:"github"`
	}
	if err := json.Unmarshal(data, &fc); err != nil {
		t.Fatal(err)
	}
	if fc.GitHub.Token != "good-token" || fc.GitHub.Login != "octo" {
		t.Fatalf("stored credential %q", fc.GitHub)
	}
}

// TestUnreadableStorage: status, logout, login and pr exit 1 with the reason
// when the keychain can't be read, never "not logged in" (spec 7.4).
func TestUnreadableStorage(t *testing.T) {
	srv := fakeUserServer(t)
	authEnv(t, srv.URL)
	setEnv(t, "FLAGWIRE_KEYRING", "")
	keyring.MockInitWithError(errors.New("no keychain here"))
	t.Cleanup(keyring.MockInit)

	check := func(name string, code int, stdout, stderr, want string) {
		t.Helper()
		if code != ExitFail || stdout != "" || stderr != want {
			t.Errorf("%s: exit %d, stdout %q, stderr %q, want exit 1 and %q", name, code, stdout, stderr, want)
		}
	}
	code, out, errOut := capture(t, []string{"auth", "status"})
	check("status", code, out, errOut, "flagwire: read stored credential: no keychain here\n")
	code, out, errOut = capture(t, []string{"auth", "logout", "github"})
	check("logout", code, out, errOut, "flagwire: delete stored credential: no keychain here\n")
	code, out, errOut = captureIn(t, "good-token", []string{"auth", "login", "github", "--token-stdin"})
	check("login", code, out, errOut, "flagwire: store credential: no keychain here\n")
	code, out, errOut = capturePR(t, commitRepo(t), nil)
	check("pr", code, out, errOut, "flagwire: no keychain here\n")
}

// TestRunAuthEmptyStdin: an empty first line is exit 1 before any request.
func TestRunAuthEmptyStdin(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("request %s %s without a token", r.Method, r.URL.Path)
	}))
	defer srv.Close()
	authEnv(t, srv.URL)
	for _, in := range []string{" ", "\ngood-token"} {
		code, out, errOut := captureIn(t, in, []string{"auth", "login", "github", "--token-stdin"})
		if code != ExitFail || out != "" || errOut != "flagwire: no token on stdin\n" {
			t.Errorf("stdin %q: exit %d, stdout %q, stderr %q", in, code, out, errOut)
		}
	}
}

func TestRunAuthEnvTokenShadowsStored(t *testing.T) {
	srv := fakeUserServer(t)
	authEnv(t, srv.URL)
	if code, _, _ := captureIn(t, "good-token", []string{"auth", "login", "github", "--token-stdin"}); code != ExitOK {
		t.Fatalf("login exit code %d, want %d", code, ExitOK)
	}
	setEnv(t, "FLAGWIRE_GITHUB_TOKEN", "env-token")
	code, stdout, _ := capture(t, []string{"auth", "status"})
	if code != ExitOK || stdout != "github: using FLAGWIRE_GITHUB_TOKEN\n" {
		t.Fatalf("status: code %d, stdout %q", code, stdout)
	}
}

func TestRunAuthLogoutTwice(t *testing.T) {
	srv := fakeUserServer(t)
	authEnv(t, srv.URL)
	if code, _, _ := captureIn(t, "good-token", []string{"auth", "login", "github", "--token-stdin"}); code != ExitOK {
		t.Fatalf("login exit code %d, want %d", code, ExitOK)
	}

	code, stdout, _ := capture(t, []string{"auth", "logout", "github"})
	if code != ExitOK || stdout != "logged out of github\n" {
		t.Fatalf("logout: code %d, stdout %q", code, stdout)
	}

	// Logging out again succeeds: deleting nothing is not an error.
	code, stdout, _ = capture(t, []string{"auth", "logout", "github"})
	if code != ExitOK || stdout != "logged out of github\n" {
		t.Fatalf("second logout: code %d, stdout %q", code, stdout)
	}

	code, stdout, _ = capture(t, []string{"auth", "status"})
	if code != ExitOK || stdout != "github: not logged in\n" {
		t.Fatalf("status after logout: code %d, stdout %q", code, stdout)
	}
}

func TestRunAuthWithGh(t *testing.T) {
	srv := fakeUserServer(t)
	authEnv(t, srv.URL)
	fakeGh(t, "#!/bin/sh\necho gho_fromgh\n")

	code, stdout, _ := capture(t, []string{"auth", "login", "github", "--with-gh"})
	if code != ExitOK || stdout != "logged in to github as octo\n" {
		t.Fatalf("login --with-gh: code %d, stdout %q", code, stdout)
	}
	if strings.Contains(stdout, "gho_fromgh") {
		t.Fatalf("login printed the token: %q", stdout)
	}

	// The credential stored is gh's token, not the login's.
	dir := os.Getenv("FLAGWIRE_CONFIG_DIR")
	data, err := os.ReadFile(filepath.Join(dir, "credentials.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fc struct {
		GitHub struct {
			Token string `json:"token"`
		} `json:"github"`
	}
	if err := json.Unmarshal(data, &fc); err != nil {
		t.Fatal(err)
	}
	if fc.GitHub.Token != "gho_fromgh" {
		t.Fatalf("stored token %q, want gho_fromgh", fc.GitHub.Token)
	}
}

func TestRunAuthWithGhFails(t *testing.T) {
	srv := fakeUserServer(t)
	authEnv(t, srv.URL)
	fakeGh(t, "#!/bin/sh\necho 'gh: not authenticated' >&2\nexit 1\n")

	code, _, stderr := capture(t, []string{"auth", "login", "github", "--with-gh"})
	if code != ExitFail {
		t.Fatalf("exit code %d, want %d", code, ExitFail)
	}
	if !strings.Contains(stderr, "gh: not authenticated") {
		t.Fatalf("stderr %q should carry gh's stderr", stderr)
	}

	// A failing gh stores nothing.
	code, stdout, _ := capture(t, []string{"auth", "status"})
	if code != ExitOK || stdout != "github: not logged in\n" {
		t.Fatalf("status: code %d, stdout %q", code, stdout)
	}
}
