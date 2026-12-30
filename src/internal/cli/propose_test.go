package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// fakeChat is an OpenAI-compatible chat completions server that answers from
// a list: each answer is the reply's content, or "" for a 503.
type fakeChat struct {
	mu      sync.Mutex
	answers []string
	bodies  []string
	auth    []string
}

func (f *fakeChat) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.bodies = append(f.bodies, string(body))
	f.auth = append(f.auth, r.Header.Get("Authorization"))
	i := len(f.bodies) - 1
	if i >= len(f.answers) || f.answers[i] == "" {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	content, _ := json.Marshal(f.answers[i])
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"choices":[{"message":{"role":"assistant","content":%s}}]}`, content)
}

// proposeModule writes a one-route module at dir (spec 7.3 test setup): a
// go.mod, a flagwire.toml and a main.go with a "GET /a" handler.
func proposeModule(t *testing.T, dir, toml string) {
	t.Helper()
	write := func(name, content string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/x\n\ngo 1.27.0\n")
	write("main.go", "package main\n\nimport (\n\t\"net/http\"\n)\n\nfunc main() {\n\th := func(w http.ResponseWriter, r *http.Request) {}\n\tmux := http.NewServeMux()\n\tmux.HandleFunc(\"GET /a\", h)\n\thttp.ListenAndServe(\":0\", mux)\n}\n")
	write("flagwire.toml", toml)
}

func TestProposeModel(t *testing.T) {
	for _, name := range []string{"FLAGWIRE_LLM_BASE_URL", "FLAGWIRE_LLM_MODEL", "FLAGWIRE_LLM_API_KEY"} {
		t.Setenv(name, "")
	}
	mod := t.TempDir()

	valid := `{"features":[{"key":"a","description":"d","candidates":["route:GET /a"],"toggles":[]}]}`
	fileOnly := "module = \"example.com/x\"\n\n[llm]\nbase_url = \"__BASE__\"\nmodel = \"test-model\"\n"

	t.Run("[llm] table alone asks the model", func(t *testing.T) {
		fake := &fakeChat{answers: []string{valid}}
		srv := httptest.NewServer(fake)
		defer srv.Close()
		proposeModule(t, mod, strings.Replace(fileOnly, "__BASE__", srv.URL, 1))

		code, out, errOut := capture(t, []string{"propose", "--dir", mod})
		if code != ExitOK {
			t.Fatalf("propose: exit code = %d, want %d (stdout %q, stderr %q)", code, ExitOK, out, errOut)
		}
		if !strings.Contains(out, "a  d") {
			t.Errorf("stdout = %q, want the line \"a  d\"", out)
		}
		data, err := os.ReadFile(filepath.Join(mod, ".flagwire", "proposals.json"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), `"source": "llm"`) || !strings.Contains(string(data), `"model": "test-model"`) {
			t.Errorf("proposals.json = %s, want source llm and model test-model", data)
		}
		if len(fake.bodies) != 1 {
			t.Fatalf("the model saw %d requests, want 1", len(fake.bodies))
		}
		if !strings.Contains(fake.bodies[0], `"temperature":0`) {
			t.Errorf("request body = %s, want \"temperature\":0", fake.bodies[0])
		}
		if fake.auth[0] != "" {
			t.Errorf("Authorization header = %q, want none without a key", fake.auth[0])
		}
	})

	t.Run("a 503 fails and leaves proposals.json as it was", func(t *testing.T) {
		before, err := os.ReadFile(filepath.Join(mod, ".flagwire", "proposals.json"))
		if err != nil {
			t.Fatal(err)
		}
		fake := &fakeChat{answers: []string{""}}
		srv := httptest.NewServer(fake)
		defer srv.Close()
		proposeModule(t, mod, strings.Replace(fileOnly, "__BASE__", srv.URL, 1))

		code, out, errOut := capture(t, []string{"propose", "--dir", mod})
		if code != ExitFail {
			t.Fatalf("propose: exit code = %d, want %d (stdout %q)", code, ExitFail, out)
		}
		want := "flagwire: cannot reach the model at " + srv.URL + ": HTTP 503; run with --no-llm to use the heuristic"
		if !strings.Contains(errOut, want) {
			t.Errorf("stderr = %q, want it to contain %q", errOut, want)
		}
		after, err := os.ReadFile(filepath.Join(mod, ".flagwire", "proposals.json"))
		if err != nil {
			t.Fatal(err)
		}
		if string(after) != string(before) {
			t.Errorf("proposals.json changed on a failed ask:\nbefore %s\nafter  %s", before, after)
		}
	})

	t.Run("the variables win over the table, and no password is printed", func(t *testing.T) {
		proposeModule(t, mod, strings.Replace(fileOnly, "__BASE__", "http://127.0.0.1:1", 1))
		fake := &fakeChat{answers: []string{valid, ""}}
		srv := httptest.NewServer(fake)
		defer srv.Close()
		withPassword := strings.Replace(srv.URL, "://", "://me:s3cret@", 1)
		t.Setenv("FLAGWIRE_LLM_BASE_URL", withPassword)
		t.Setenv("FLAGWIRE_LLM_MODEL", "other-model")
		t.Setenv("FLAGWIRE_LLM_API_KEY", "the-key")

		code, out, errOut := capture(t, []string{"propose", "--dir", mod, "--json"})
		if code != ExitOK || !strings.Contains(out, `"model": "other-model"`) || !strings.Contains(out, `"schema": "flagwire.proposals/v1"`) {
			t.Fatalf("propose: exit code = %d (stdout %q, stderr %q), want 0 and the variable's model", code, out, errOut)
		}
		if fake.auth[0] != "Bearer the-key" {
			t.Errorf("Authorization header = %q, want the key", fake.auth[0])
		}
		code, _, errOut = capture(t, []string{"propose", "--dir", mod})
		want := "flagwire: cannot reach the model at " + srv.URL + ": HTTP 503; run with --no-llm to use the heuristic\n"
		if code != ExitFail || errOut != want {
			t.Errorf("exit code = %d, stderr = %q, want %d and %q", code, errOut, ExitFail, want)
		}
	})

	t.Run("three invalid answers warn and use the heuristic", func(t *testing.T) {
		fake := &fakeChat{answers: []string{"a", "b", "c", valid}}
		srv := httptest.NewServer(fake)
		defer srv.Close()
		proposeModule(t, mod, strings.Replace(fileOnly, "__BASE__", srv.URL, 1))
		code, out, errOut := capture(t, []string{"propose", "--dir", mod})
		want := "a  Routes under /a (1 route)\n  GET /a\nnext: flagwire apply KEY puts a feature's routes or jobs behind a flag; flagwire adopt NAME turns a toggle into one\n"
		if code != ExitOK || out != want || errOut != "flagwire: warning: the model's proposals were invalid 3 times; using the heuristic\n" {
			t.Errorf("exit code = %d, stdout = %q, stderr = %q, want 0, the heuristic and the warning", code, out, errOut)
		}
	})

	t.Run("[llm] table without base_url", func(t *testing.T) {
		proposeModule(t, mod, "module = \"example.com/x\"\n\n[llm]\nmodel = \"test-model\"\n")
		code, out, errOut := capture(t, []string{"propose", "--dir", mod})
		if code != ExitFail {
			t.Fatalf("propose: exit code = %d, want %d (stdout %q)", code, ExitFail, out)
		}
		if !strings.Contains(errOut, "no base URL for the model; set base_url in [llm] or FLAGWIRE_LLM_BASE_URL") {
			t.Errorf("stderr = %q, want the no-base-URL message", errOut)
		}
		code, out, errOut = capture(t, []string{"propose", "--no-llm", "--dir", mod})
		if code != ExitOK {
			t.Fatalf("propose --no-llm: exit code = %d, want %d (stdout %q, stderr %q)", code, ExitOK, out, errOut)
		}
		data, err := os.ReadFile(filepath.Join(mod, ".flagwire", "proposals.json"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), `"source": "heuristic"`) {
			t.Errorf("proposals.json = %s, want source heuristic", data)
		}
	})

	t.Run("base URL from the variable without a model", func(t *testing.T) {
		proposeModule(t, mod, "module = \"example.com/x\"\n")
		t.Setenv("FLAGWIRE_LLM_BASE_URL", "http://127.0.0.1:1")
		code, out, errOut := capture(t, []string{"propose", "--dir", mod})
		if code != ExitFail {
			t.Fatalf("propose: exit code = %d, want %d (stdout %q)", code, ExitFail, out)
		}
		if !strings.Contains(errOut, "no model name; set model in [llm] or FLAGWIRE_LLM_MODEL") {
			t.Errorf("stderr = %q, want the no-model-name message", errOut)
		}
		code, out, errOut = capture(t, []string{"propose", "--no-llm", "--dir", mod})
		if code != ExitOK {
			t.Fatalf("propose --no-llm: exit code = %d, want %d (stdout %q, stderr %q)", code, ExitOK, out, errOut)
		}
	})
}

// TestPrintProposals checks the plain propose output (spec 6.4): each
// feature's line, its candidates as "job TARGET" or the route id, its
// toggles as "toggle NAME", and the next-step line; nothing for no features.
func TestPrintProposals(t *testing.T) {
	var buf bytes.Buffer
	printProposals(&buf, []scan.Feature{{
		Key:         "admin",
		Description: "d",
		Candidates:  []string{"job:web.tick", "route:GET /admin/x"},
		Toggles:     []string{"env:FEATURE_ADMIN"},
	}})
	want := "admin  d\n  job web.tick\n  GET /admin/x\n  toggle FEATURE_ADMIN\nnext: flagwire apply KEY puts a feature's routes or jobs behind a flag; flagwire adopt NAME turns a toggle into one\n"
	if buf.String() != want {
		t.Errorf("printProposals = %q, want %q", buf.String(), want)
	}

	buf.Reset()
	printProposals(&buf, nil)
	if buf.Len() != 0 {
		t.Errorf("printProposals with no features = %q, want nothing", buf.String())
	}
}
