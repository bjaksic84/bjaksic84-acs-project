package cli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// fakeGitHub is a stand-in for the GitHub REST API: it records every
// request as "METHOD path", keeps the POST bodies, and answers the repo GET
// and the pulls POST with configurable status and JSON.
type fakeGitHub struct {
	mu       sync.Mutex
	serve    *httptest.Server
	reqs     []string
	bodies   []string
	getCode  int
	getBody  string
	postCode int
	postBody string
}

func newFakeGitHub(t *testing.T) *fakeGitHub {
	t.Helper()
	f := &fakeGitHub{getCode: 200, getBody: `{"default_branch":"trunk"}`,
		postCode: 201, postBody: `{"html_url":"https://github.com/octo/shop/pull/1"}`}
	f.serve = httptest.NewServer(f.handler())
	t.Cleanup(f.serve.Close)
	return f
}

func (f *fakeGitHub) handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		defer f.mu.Unlock()
		f.reqs = append(f.reqs, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/repos/octo/shop":
			w.WriteHeader(f.getCode)
			io.WriteString(w, f.getBody)
		case r.Method == http.MethodPost && r.URL.Path == "/repos/octo/shop/pulls":
			f.bodies = append(f.bodies, string(body))
			w.WriteHeader(f.postCode)
			io.WriteString(w, f.postBody)
		default:
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `{"message":"unknown route"}`)
		}
	}
}

// requests returns the recorded "METHOD path" strings in order.
func (f *fakeGitHub) requests() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.reqs...)
}

// postBodies returns the recorded pulls POST bodies in order.
func (f *fakeGitHub) postBodies() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.bodies...)
}

// flagwireCommit makes an empty commit with the given subject plus the
// spec's Flags:, Verified: and Generated-by: trailers.
func flagwireCommit(t *testing.T, dir, subject, flags string) {
	t.Helper()
	msg := subject + "\n\n" +
		"Flags: " + flags + "\n" +
		"Verified: go build ./... && go test ./...\n" +
		"Generated-by: flagwire dev\n"
	cmd := exec.Command("git", "commit", "--allow-empty", "-m", msg)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git commit %q: %v\n%s", subject, err, out)
	}
}

// prFixture builds the repo the TestRunPR cases run on: commitRepo on
// flagwire/two with a flagwire.toml (env_prefix SHOP_) and a flags.json
// (old on, new off), two flagwire commits (old+gone, then new), and a remote
// up whose fetch URL is a fake GitHub URL and whose push URL is the bare.
func prFixture(t *testing.T, gh *fakeGitHub) (dir, bare string) {
	t.Helper()
	t.Setenv("FLAGWIRE_GITHUB_TOKEN", "ghp_test")
	t.Setenv("FLAGWIRE_GITHUB_API_URL", gh.serve.URL)
	dir = commitRepo(t)
	git(t, dir, "checkout", "-b", "flagwire/two")
	if err := os.WriteFile(filepath.Join(dir, "flagwire.toml"), []byte("env_prefix = \"SHOP_\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	manifest := "{\n" +
		"  \"flags\": {\n" +
		"    \"new\": {\"flagType\": \"boolean\", \"defaultValue\": false, \"description\": \"the new flag\"},\n" +
		"    \"old\": {\"flagType\": \"boolean\", \"defaultValue\": true, \"description\": \"the old flag\"}\n" +
		"  }\n" +
		"}\n"
	if err := os.WriteFile(filepath.Join(dir, "flags.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-m", "add the flag manifest")
	flagwireCommit(t, dir, "flagwire: add the old flag", "old, gone")
	flagwireCommit(t, dir, "flagwire: add the new flag", "new")
	bare = t.TempDir()
	git(t, dir, "init", "--bare", bare)
	git(t, dir, "remote", "add", "up", "https://x-access-token:TOKEN@github.com/octo/shop.git")
	git(t, dir, "remote", "set-url", "--push", "up", bare)
	return dir, bare
}

// refInBare reports whether the bare repo has the branch ref.
func refInBare(t *testing.T, bare, branch string) bool {
	t.Helper()
	cmd := exec.Command("git", "cat-file", "-e", "refs/heads/"+branch)
	cmd.Dir = bare
	return cmd.Run() == nil
}

// TestRunPR checks the whole flagwire pr flow of spec 7.4 against a fake
// GitHub and a bare remote: the requests made, the PR title, base, head and
// body rows, the exact refusal lines, and that no token ever reaches the
// output.
func TestRunPR(t *testing.T) {
	branch := "flagwire/two"
	cases := []struct {
		name        string
		adjust      func(t *testing.T, dir, bare string)
		getCode     int
		getBody     string
		postCode    int
		postBody    string
		args        []string
		wantCode    int
		wantOut     string
		wantErr     string
		errContains string
		wantReqs    []string
		bodyHas     []string
		bodyNot     []string
		pushed      bool
	}{
		{
			name:     "as-is opens the pull request",
			args:     []string{"--repo", "octo/shop", "--remote", "up"},
			wantCode: ExitOK,
			wantOut:  "opened https://github.com/octo/shop/pull/1\n",
			wantReqs: []string{"GET /repos/octo/shop", "POST /repos/octo/shop/pulls"},
			bodyHas: []string{
				`"title":"flagwire: add the new flag"`,
				`"head":"flagwire/two"`,
				`"base":"trunk"`,
				`"draft":false`,
				"| `new` | off | `SHOP_NEW` | 0 |",
				"| `old` | on | `SHOP_OLD` | 0 |",
			},
			pushed: true,
		},
		{
			name: "base from the remote ref",
			adjust: func(t *testing.T, dir string, _ string) {
				git(t, dir, "update-ref", "refs/remotes/up/main", "HEAD~1")
			},
			args:     []string{"--repo", "octo/shop", "--remote", "up", "--base", "main"},
			wantCode: ExitOK,
			wantOut:  "opened https://github.com/octo/shop/pull/1\n",
			wantReqs: []string{"POST /repos/octo/shop/pulls"},
			bodyHas:  []string{`"base":"main"`, "| `new` | off | `SHOP_NEW` | 0 |"},
			bodyNot:  []string{"`old`"},
			pushed:   true,
		},
		{
			name:     "default branch lookup fails",
			getCode:  500,
			getBody:  `{"message":"nope"}`,
			args:     []string{"--repo", "octo/shop", "--remote", "up"},
			wantCode: ExitFail,
			wantErr:  "flagwire: default branch of octo/shop: HTTP 500 Internal Server Error: nope; pass --base BRANCH\n",
			wantReqs: []string{"GET /repos/octo/shop"},
		},
		{
			name:     "pull request rejected",
			postCode: 422,
			postBody: `{"message":"invalid base"}`,
			args:     []string{"--repo", "octo/shop", "--remote", "up"},
			wantCode: ExitFail,
			wantErr:  "flagwire: HTTP 422 Unprocessable Entity: invalid base\n",
			wantReqs: []string{"GET /repos/octo/shop", "POST /repos/octo/shop/pulls"},
			pushed:   true,
		},
		{
			name: "push fails",
			adjust: func(t *testing.T, dir string, bare string) {
				git(t, dir, "remote", "set-url", "--push", "up", filepath.Join(bare, "nonexistent.git"))
			},
			args:        []string{"--repo", "octo/shop", "--remote", "up"},
			wantCode:    ExitFail,
			errContains: "git push",
			wantReqs:    []string{"GET /repos/octo/shop"},
		},
		{
			name:     "empty range has no flags",
			args:     []string{"--repo", "octo/shop", "--remote", "up", "--base", "flagwire/two"},
			wantCode: ExitFail,
			wantErr:  "flagwire: no flagwire flags on flagwire/two\n",
			wantReqs: nil,
		},
		{
			name: "no flags left in the manifest",
			adjust: func(t *testing.T, dir string, _ string) {
				if err := os.WriteFile(filepath.Join(dir, "flags.json"), []byte("{}\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				git(t, dir, "add", "flags.json")
				git(t, dir, "commit", "-m", "empty the flag manifest")
			},
			args:     []string{"--repo", "octo/shop", "--remote", "up"},
			wantCode: ExitFail,
			wantErr:  "flagwire: no flagwire flags on flagwire/two\n",
			wantReqs: []string{"GET /repos/octo/shop"},
		},
		{
			name: "not on a flagwire branch",
			adjust: func(t *testing.T, dir string, _ string) {
				git(t, dir, "checkout", "-b", "flagwire-two")
			},
			args:     []string{"--repo", "octo/shop", "--remote", "up"},
			wantCode: ExitFail,
			wantErr:  "flagwire: not on a flagwire branch\n",
			wantReqs: nil,
		},
		{
			name:     "no such remote",
			args:     []string{"--remote", "nope"},
			wantCode: ExitFail,
			wantErr:  "flagwire: no remote \"nope\"; pass --repo OWNER/NAME\n",
			wantReqs: nil,
		},
		{
			name: "remote is not a GitHub repository",
			adjust: func(t *testing.T, dir string, _ string) {
				git(t, dir, "remote", "set-url", "up", "https://oauth2:glpat%SECRET@gitlab.com/g/p.git")
			},
			args:     []string{"--remote", "up"},
			wantCode: ExitFail,
			wantErr:  "flagwire: remote \"up\" (https://gitlab.com/g/p.git) is not a GitHub repository; pass --repo OWNER/NAME\n",
			wantReqs: nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gh := newFakeGitHub(t)
			if tc.getCode != 0 {
				gh.getCode = tc.getCode
			}
			if tc.getBody != "" {
				gh.getBody = tc.getBody
			}
			if tc.postCode != 0 {
				gh.postCode = tc.postCode
			}
			if tc.postBody != "" {
				gh.postBody = tc.postBody
			}
			dir, bare := prFixture(t, gh)
			if tc.adjust != nil {
				tc.adjust(t, dir, bare)
			}
			code, out, errOut := capturePR(t, dir, tc.args)
			if code != tc.wantCode {
				t.Fatalf("exit code = %d, want %d (stdout %q, stderr %q)", code, tc.wantCode, out, errOut)
			}
			if tc.wantOut != "" && out != tc.wantOut {
				t.Fatalf("stdout = %q, want %q", out, tc.wantOut)
			}
			if tc.wantErr != "" && errOut != tc.wantErr {
				t.Fatalf("stderr = %q, want %q", errOut, tc.wantErr)
			}
			if tc.errContains != "" && !strings.Contains(errOut, tc.errContains) {
				t.Fatalf("stderr %q does not contain %q", errOut, tc.errContains)
			}
			reqs := gh.requests()
			if len(reqs) != len(tc.wantReqs) {
				t.Fatalf("requests = %v, want %v", reqs, tc.wantReqs)
			}
			for i := range reqs {
				if reqs[i] != tc.wantReqs[i] {
					t.Fatalf("request %d = %q, want %q (all %v)", i, reqs[i], tc.wantReqs[i], reqs)
				}
			}
			for _, sub := range tc.bodyHas {
				if !strings.Contains(strings.Join(gh.postBodies(), ""), sub) {
					t.Fatalf("PR body does not contain %q:\n%s", sub, strings.Join(gh.postBodies(), ""))
				}
			}
			for _, sub := range tc.bodyNot {
				if strings.Contains(strings.Join(gh.postBodies(), ""), sub) {
					t.Fatalf("PR body contains %q, want it absent:\n%s", sub, strings.Join(gh.postBodies(), ""))
				}
			}
			got := refInBare(t, bare, branch)
			if got != tc.pushed {
				t.Fatalf("branch %s in bare = %v, want %v", branch, got, tc.pushed)
			}
			combined := out + errOut
			for _, secret := range []string{"TOKEN", "SECRET", "ghp_test"} {
				if strings.Contains(combined, secret) {
					t.Fatalf("output contains the secret %q:\n%s", secret, combined)
				}
			}
		})
	}
}
