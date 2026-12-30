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
		if ok || err == nil || err.Error() != "no answer in 200ms" {
			t.Fatalf("ok=%v err=%v, want no answer in 200ms", ok, err)
		}
	})
}

// TestAskJobs: the sent document leaves the anonymous jobs out (spec 7.3),
// so a reply that names one comes back unknown; Ask leaves doc untouched.
func TestAskJobs(t *testing.T) {
	doc := testDoc()
	doc.Candidates = append(doc.Candidates,
		scan.Candidate{ID: "job:main.tick", Kind: "job", Target: "main.tick", Anonymous: false},
		scan.Candidate{ID: "job:main.main.func1", Kind: "job", Target: "main.main.func1", Anonymous: true},
	)
	bad := `{"features":[{"key":"a","candidates":["job:main.tick","job:main.main.func1"]}]}`
	s, bodies := listServer(t, []string{bad, validAnswer})
	got, ok, err := Ask(s.URL, "fake-model", "the-key", doc)
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v, want ok with no error", ok, err)
	}
	if !reflect.DeepEqual(got, wantFeatures) {
		t.Errorf("features = %+v, want %+v", got, wantFeatures)
	}
	if len(*bodies) != 2 {
		t.Fatalf("saw %d requests, want 2", len(*bodies))
	}
	if !strings.Contains((*bodies)[0], "job:main.tick") {
		t.Errorf("first body does not contain %q", "job:main.tick")
	}
	if strings.Contains((*bodies)[0], "job:main.main.func1") {
		t.Errorf("first body contains the anonymous job %q", "job:main.main.func1")
	}
	roles, lastUser := secondRolesAndUser(t, (*bodies)[1])
	if !reflect.DeepEqual(roles, []string{"system", "user", "assistant", "user"}) {
		t.Errorf("second roles = %v, want [system user assistant user]", roles)
	}
	if !strings.Contains(lastUser, `unknown candidate "job:main.main.func1"`) {
		t.Errorf("second user message does not list the problem: %q", lastUser)
	}
	if len(doc.Candidates) != 4 {
		t.Errorf("doc.Candidates has %d entries, want 4", len(doc.Candidates))
	}
}

// TestAskRequest: what Ask sends (spec 7.3): the prompt, the answer's schema,
// the model's name, and on a retry the reply as it came and every problem.
func TestAskRequest(t *testing.T) {
	if timeout != 5*time.Minute {
		t.Errorf("timeout = %s, want 5m0s", timeout)
	}
	doc := askDoc()
	// First, so that filtering in place would move it (the fallback needs it).
	doc.Toggles = append([]scan.Toggle{{ID: "env:A", Kind: "env", Name: "A"}}, doc.Toggles...)
	doc.Flags = []scan.FlagUse{{ID: "openfeature:old"}}
	before := fmt.Sprint(doc)

	bad := "```json\n" + `{"features":[{"key":"B","candidates":["route:GET /a"],"toggles":["env:A"]}]}` + "\n```"
	s, bodies := listServer(t, []string{bad, validAnswer})
	if _, ok, err := Ask(s.URL, "some-model", "", doc); !ok || err != nil {
		t.Fatalf("ok=%v err=%v, want ok with no error", ok, err)
	}
	if after := fmt.Sprint(doc); after != before {
		t.Errorf("Ask changed the document:\nbefore %s\nafter  %s", before, after)
	}

	type object struct {
		Required   []string `json:"required"`
		Additional *bool    `json:"additionalProperties"`
		Properties map[string]struct {
			Items *object `json:"items"`
		} `json:"properties"`
	}
	var req struct {
		Model    string
		Messages []struct{ Role, Content string }
		Format   struct {
			Type   string
			Schema struct {
				Name   string
				Strict bool
				Schema object
			} `json:"json_schema"`
		} `json:"response_format"`
	}
	if err := json.Unmarshal([]byte((*bodies)[1]), &req); err != nil {
		t.Fatal(err)
	}
	if req.Model != "some-model" {
		t.Errorf("model = %q, want some-model", req.Model)
	}
	f := req.Format
	if f.Type != "json_schema" || f.Schema.Name != "flagwire_proposals" || !f.Schema.Strict {
		t.Errorf("response_format = %+v, want a strict json_schema named flagwire_proposals", f)
	}
	feature := f.Schema.Schema.Properties["features"].Items
	if feature == nil {
		t.Fatal("the schema has no features array")
	}
	for _, o := range []struct {
		name string
		got  object
		want []string
	}{
		{"the answer", f.Schema.Schema, []string{"features"}},
		{"a feature", *feature, []string{"key", "description", "candidates", "toggles"}},
	} {
		if !reflect.DeepEqual(o.got.Required, o.want) || o.got.Additional == nil || *o.got.Additional {
			t.Errorf("%s: required %v, additionalProperties %v, want %v and false", o.name, o.got.Required, o.got.Additional, o.want)
		}
	}
	if len(req.Messages) != 4 {
		t.Fatalf("%d messages, want 4", len(req.Messages))
	}
	if m := req.Messages[0]; m.Role != "system" || !strings.Contains(m.Content, "Copy each id exactly") {
		t.Errorf("the first message is %+v, want the prompt", m)
	}
	if user := req.Messages[1].Content; strings.Contains(user, "openfeature:old") || !strings.Contains(user, `"flags":[]`) {
		t.Errorf("the document sent is %s, want an empty flags list", user)
	}
	if got := req.Messages[2].Content; got != bad {
		t.Errorf("the reply is sent back as %q, want %q", got, bad)
	}
	want := `bad key "B": want ^[a-z][a-z0-9-]{0,40}$` + "\n" + `unknown toggle "env:A"`
	if got := req.Messages[3].Content; got != want {
		t.Errorf("problems = %q, want %q", got, want)
	}
}
