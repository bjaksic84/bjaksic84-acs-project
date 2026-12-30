package propose

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// askDoc is TestValidate's document plus a string env toggle and a boolean
// cli-flag toggle, neither of which may reach the model (spec 7.3).
func askDoc() scan.ScanDoc {
	doc := testDoc()
	doc.Toggles = append(doc.Toggles,
		scan.Toggle{ID: "env:ADDR", Kind: "env", Name: "ADDR", Boolean: false},
		scan.Toggle{ID: "flag:verbose", Kind: "cli-flag", Name: "verbose", Boolean: true},
	)
	return doc
}

// listServer answers each request with the next reply in order: a reply of
// "http:<status>" is answered with that status, anything else is the message
// content. It records the request bodies.
func listServer(t *testing.T, replies []string) (*httptest.Server, *[]string) {
	t.Helper()
	var bodies []string
	i := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(data))
		reply := replies[i]
		i++
		w.Header().Set("Content-Type", "application/json")
		if strings.HasPrefix(reply, "http:") {
			code, _ := strconv.Atoi(strings.TrimPrefix(reply, "http:"))
			w.WriteHeader(code)
			fmt.Fprint(w, `{"error":{"message":"overloaded"}}`)
			return
		}
		content, _ := json.Marshal(reply)
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%s}}]}`, content)
	}))
	t.Cleanup(s.Close)
	return s, &bodies
}

// wantFeatures is the clean-up of the valid answer below, sorted by key.
var wantFeatures = []scan.Feature{
	{Key: "alpha", Description: "first", Candidates: []string{"route:GET /a"}, Toggles: []string{}},
	{Key: "zeta", Description: "second thing", Candidates: []string{"route:GET /b"}, Toggles: []string{"env:FEATURE_X"}},
}

// validAnswer is a valid reply with the features unsorted and a line break
// in one description.
const validAnswer = `{"features":[
	{"key":"zeta","description":"second\n thing","candidates":["route:GET /b"],"toggles":["env:FEATURE_X"]},
	{"key":"alpha","description":"first","candidates":["route:GET /a"],"toggles":[]}
]}`

// checkBodies says that no body carries the excluded toggles or the key.
func checkBodies(t *testing.T, bodies []string) {
	t.Helper()
	for i, b := range bodies {
		for _, banned := range []string{"ADDR", "verbose", "the-key"} {
			if strings.Contains(b, banned) {
				t.Errorf("body %d contains %q", i, banned)
			}
		}
	}
}

// secondRolesAndUser returns the roles and the last user message's content
// of the second request's body.
func secondRolesAndUser(t *testing.T, body string) ([]string, string) {
	t.Helper()
	var parsed struct {
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}
	if err := json.Unmarshal([]byte(body), &parsed); err != nil {
		t.Fatalf("second body is not JSON: %v", err)
	}
	roles := make([]string, 0, len(parsed.Messages))
	lastUser := ""
	for _, m := range parsed.Messages {
		roles = append(roles, m.Role)
		if m.Role == "user" {
			lastUser = m.Content
		}
	}
	return roles, lastUser
}

func TestAsk(t *testing.T) {
	t.Run("a valid answer", func(t *testing.T) {
		s, bodies := listServer(t, []string{validAnswer})
		got, ok, err := Ask(s.URL, "fake-model", "the-key", askDoc())
		if err != nil || !ok {
			t.Fatalf("ok=%v err=%v, want ok with no error", ok, err)
		}
		if !reflect.DeepEqual(got, wantFeatures) {
			t.Errorf("features = %+v, want %+v", got, wantFeatures)
		}
		if len(*bodies) != 1 {
			t.Fatalf("saw %d requests, want 1", len(*bodies))
		}
		roles, user := secondRolesAndUser(t, (*bodies)[0])
		if !reflect.DeepEqual(roles, []string{"system", "user"}) {
			t.Errorf("roles = %v, want [system user]", roles)
		}
		for _, id := range []string{"route:GET /a", "route:GET /b", "env:FEATURE_X"} {
			if !strings.Contains(user, id) {
				t.Errorf("user message does not contain %q", id)
			}
		}
		checkBodies(t, *bodies)
	})

	t.Run("an invalid answer, then a valid one", func(t *testing.T) {
		bad := `{"features":[{"key":"a","candidates":["route:GET /nope"]}]}`
		s, bodies := listServer(t, []string{bad, validAnswer})
		got, ok, err := Ask(s.URL, "fake-model", "the-key", askDoc())
		if err != nil || !ok {
			t.Fatalf("ok=%v err=%v, want ok with no error", ok, err)
		}
		if !reflect.DeepEqual(got, wantFeatures) {
			t.Errorf("features = %+v, want %+v", got, wantFeatures)
		}
		if len(*bodies) != 2 {
			t.Fatalf("saw %d requests, want 2", len(*bodies))
		}
		roles, lastUser := secondRolesAndUser(t, (*bodies)[1])
		if !reflect.DeepEqual(roles, []string{"system", "user", "assistant", "user"}) {
			t.Errorf("second roles = %v, want [system user assistant user]", roles)
		}
		if !strings.Contains(lastUser, `unknown candidate "route:GET /nope"`) {
			t.Errorf("second user message does not list the problem: %q", lastUser)
		}
		checkBodies(t, *bodies)
	})

	t.Run("three invalid answers; the fourth is never asked", func(t *testing.T) {
		s, bodies := listServer(t, []string{
			"I suggest these features",
			`{}`,
			`{"features":[{"key":"a"}]}`,
			validAnswer,
		})
		got, ok, err := Ask(s.URL, "fake-model", "the-key", askDoc())
		if ok || err != nil || got != nil {
			t.Fatalf("ok=%v err=%v features=%+v, want ok=false with no error", ok, err, got)
		}
		if len(*bodies) != 3 {
			t.Fatalf("saw %d requests, want 3", len(*bodies))
		}
	})

	t.Run("a 503 on the second request", func(t *testing.T) {
		bad := `{"features":[{"key":"a","candidates":["route:GET /nope"]}]}`
		s, bodies := listServer(t, []string{bad, "http:503"})
		_, ok, err := Ask(s.URL, "fake-model", "the-key", askDoc())
		if ok || err == nil {
			t.Fatalf("ok=%v err=%v, want an error", ok, err)
		}
		if !strings.Contains(err.Error(), "503") {
			t.Errorf("err = %v, want the status in it", err)
		}
		if strings.Contains(err.Error(), "the-key") {
			t.Errorf("err = %v, must not carry the key", err)
		}
		if len(*bodies) != 2 {
			t.Fatalf("saw %d requests, want 2", len(*bodies))
		}
	})

	t.Run("a server slower than the timeout", func(t *testing.T) {
		old := timeout
		timeout = 200 * time.Millisecond
		t.Cleanup(func() { timeout = old })
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(500 * time.Millisecond)
			fmt.Fprint(w, `{"choices":[{"message":{"content":"{}"}}]}`)
		}))
		t.Cleanup(s.Close)
		_, ok, err := Ask(s.URL, "fake-model", "the-key", askDoc())
		if ok || err == nil {
			t.Fatalf("ok=%v err=%v, want an error for the timeout", ok, err)
		}
	})
}
