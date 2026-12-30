package propose

import (
	"reflect"
	"strings"
	"testing"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

func TestStripFence(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "fence with a json tag",
			in:   "```json\n{\"features\":[]}\n```",
			want: "{\"features\":[]}",
		},
		{
			name: "fence without a tag",
			in:   "```\n{\"features\":[]}\n```",
			want: "{\"features\":[]}",
		},
		{
			name: "no fence",
			in:   "{\"features\":[]}",
			want: "{\"features\":[]}",
		},
		{
			name: "fence with surrounding whitespace",
			in:   "\n  ```json\n{}\n```  \n",
			want: "{}",
		},
		{
			name: "a fence that isn't closed stays as it is",
			in:   "```json\n{}",
			want: "```json\n{}",
		},
		{
			name: "three backticks alone stay as they are",
			in:   "```",
			want: "```",
		},
		{
			name: "JSON on the fence's first line",
			in:   "```{\n}```",
			want: "{\n}",
		},
		{
			name: "text before the fence stays as it is",
			in:   "Here you go:\n```json\n{}\n```",
			want: "Here you go:\n```json\n{}\n```",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := StripFence(tc.in); got != tc.want {
				t.Errorf("StripFence(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

// testDoc is Validate's document: two candidates and one boolean env
// toggle (the TestValidate inputs from the slice card).
func testDoc() scan.ScanDoc {
	return scan.ScanDoc{
		Candidates: []scan.Candidate{
			{ID: "route:GET /a"},
			{ID: "route:GET /b"},
		},
		Toggles: []scan.Toggle{
			{ID: "env:FEATURE_X", Kind: "env", Name: "FEATURE_X", Boolean: true},
		},
	}
}

func TestValidate(t *testing.T) {
	doc := testDoc()

	tests := []struct {
		name        string
		content     string
		want        []string // the exact problems, when set
		wantOneWith string   // exactly one problem containing this
	}{
		{
			name:        "plain text",
			content:     "I suggest these features",
			wantOneWith: `not a JSON object with a "features" array:`,
		},
		{
			name:        "empty object",
			content:     `{}`,
			wantOneWith: `not a JSON object with a "features" array:`,
		},
		{
			name:        "null",
			content:     `null`,
			wantOneWith: `not a JSON object with a "features" array:`,
		},
		{
			name:    "bare array",
			content: `[]`,
			want:    []string{`not a JSON object with a "features" array: got a JSON array`},
		},
		{
			name:    "features that isn't an array",
			content: `{"features":{}}`,
			want:    []string{`not a JSON object with a "features" array: got a JSON object at features`},
		},
		{
			name:    "a key of 42 characters",
			content: `{"features":[{"key":"` + strings.Repeat("a", 42) + `","candidates":["route:GET /a"]}]}`,
			want:    []string{`bad key "` + strings.Repeat("a", 42) + `": want ^[a-z][a-z0-9-]{0,40}$`},
		},
		{
			name:    "a key of 41 characters",
			content: `{"features":[{"key":"` + strings.Repeat("a", 41) + `","candidates":["route:GET /a"]}]}`,
		},
		{
			name:    "a toggle in two features",
			content: `{"features":[{"key":"a","toggles":["env:FEATURE_X"]},{"key":"b","toggles":["env:FEATURE_X"]}]}`,
			want:    []string{`"env:FEATURE_X" is in two features`},
		},
		{
			name:    "bad key",
			content: `{"features":[{"key":"Admin","candidates":["route:GET /a"]}]}`,
			want:    []string{`bad key "Admin": want ^[a-z][a-z0-9-]{0,40}$`},
		},
		{
			name:    "duplicate key",
			content: `{"features":[{"key":"a","candidates":["route:GET /a"]},{"key":"a","candidates":["route:GET /b"]}]}`,
			want:    []string{`duplicate key "a"`},
		},
		{
			name:    "unknown candidate",
			content: `{"features":[{"key":"a","candidates":["route:GET /nope"]}]}`,
			want:    []string{`unknown candidate "route:GET /nope"`},
		},
		{
			name:    "unknown toggle",
			content: `{"features":[{"key":"a","toggles":["env:ADDR"]}]}`,
			want:    []string{`unknown toggle "env:ADDR"`},
		},
		{
			name:    "id in two features",
			content: `{"features":[{"key":"a","candidates":["route:GET /a"]},{"key":"b","candidates":["route:GET /a"]}]}`,
			want:    []string{`"route:GET /a" is in two features`},
		},
		{
			name:    "names no candidate or toggle",
			content: `{"features":[{"key":"a"}]}`,
			want:    []string{`feature "a" names no candidate or toggle`},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, problems := Validate(doc, tc.content)
			if tc.wantOneWith != "" {
				if len(problems) != 1 {
					t.Fatalf("problems = %v, want exactly one", problems)
				}
				if !strings.Contains(problems[0], tc.wantOneWith) {
					t.Errorf("problem %q does not contain %q", problems[0], tc.wantOneWith)
				}
				return
			}
			if !reflect.DeepEqual(problems, tc.want) {
				t.Errorf("problems = %v, want %v", problems, tc.want)
			}
		})
	}

	t.Run("valid, unsorted, an id twice, a line break in the description", func(t *testing.T) {
		content := `{"features":[
			{"key":"zeta","description":"second\n thing here","candidates":["route:GET /b"],"toggles":[]},
			{"key":"alpha","description":"first","candidates":["route:GET /a","route:GET /a"],"toggles":["env:FEATURE_X"]}
		]}`
		got, problems := Validate(doc, content)
		if len(problems) != 0 {
			t.Fatalf("problems = %v, want none", problems)
		}
		want := []scan.Feature{
			{Key: "alpha", Description: "first", Candidates: []string{"route:GET /a"}, Toggles: []string{"env:FEATURE_X"}},
			{Key: "zeta", Description: "second thing here", Candidates: []string{"route:GET /b"}, Toggles: []string{}},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("features = %+v, want %+v", got, want)
		}
	})

	t.Run("ids that come unsorted", func(t *testing.T) {
		got, problems := Validate(doc, `{"features":[{"key":"a","candidates":["route:GET /b","route:GET /a"]}]}`)
		if len(problems) != 0 || !reflect.DeepEqual(got[0].Candidates, []string{"route:GET /a", "route:GET /b"}) {
			t.Errorf("features = %+v, problems = %v, want the ids sorted", got, problems)
		}
	})

	t.Run("valid answer in a code fence", func(t *testing.T) {
		content := "```json\n" + `{"features":[{"key":"a","candidates":["route:GET /a"]}]}` + "\n```"
		_, problems := Validate(doc, content)
		if len(problems) != 0 {
			t.Fatalf("problems = %v, want none", problems)
		}
	})
}
