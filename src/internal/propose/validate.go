// Package propose builds the feature proposals for `flagwire propose`,
// either heuristically (spec 6.4) or with the configured model (spec 7.3).
package propose

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// keyPattern is the feature key pattern (spec 7.3, the response schema).
var keyPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,40}$`)

// StripFence removes one pair of surrounding code fences, when the whole
// string, ignoring surrounding whitespace, is a fenced block, optionally
// with a language tag on the first line, e.g. ```json. Anything else
// comes back unchanged.
func StripFence(s string) string {
	t := strings.TrimSpace(s)
	if len(t) < 6 || !strings.HasPrefix(t, "```") || !strings.HasSuffix(t, "```") {
		return s
	}
	inner := t[3 : len(t)-3]
	if i := strings.IndexByte(inner, '\n'); i >= 0 {
		if isLangTag(strings.TrimSpace(inner[:i])) {
			inner = inner[i+1:]
		}
	}
	return strings.TrimSpace(inner)
}

// isLangTag reports whether a fence first line is a language tag: empty,
// or only letters, digits, '_' and '-'.
func isLangTag(line string) bool {
	if line == "" {
		return true
	}
	for _, r := range line {
		switch {
		case r == '_' || r == '-' || r >= '0' && r <= '9':
		case r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z':
		default:
			return false
		}
	}
	return true
}

// Validate checks a model reply against the document that was sent
// (spec 7.3). It trims whitespace and one surrounding code fence, then
// requires a JSON object with a "features" array whose keys match
// keyPattern and are unique, whose ids are all in the sent document and
// each in at most one feature, and whose features each name at least one
// id. It returns the features sorted by key, their ids sorted and each
// once, descriptions on one line, and one problem per line found.
func Validate(doc scan.ScanDoc, content string) ([]scan.Feature, []string) {
	var parsed struct {
		Features []struct {
			Key         string   `json:"key"`
			Description string   `json:"description"`
			Candidates  []string `json:"candidates"`
			Toggles     []string `json:"toggles"`
		} `json:"features"`
	}
	s := strings.TrimSpace(StripFence(content))
	if err := json.Unmarshal([]byte(s), &parsed); err != nil {
		reason := err.Error()
		// The type error's own text prints parsed's Go type; the model needs
		// to know what it sent and where.
		var te *json.UnmarshalTypeError
		if errors.As(err, &te) {
			reason = "got a JSON " + te.Value
			if te.Field != "" {
				reason += " at " + te.Field
			}
		}
		return nil, []string{"not a JSON object with a \"features\" array: " + reason}
	}
	if parsed.Features == nil {
		return nil, []string{"not a JSON object with a \"features\" array: no features field"}
	}

	knownCandidate := map[string]bool{}
	for _, c := range doc.Candidates {
		knownCandidate[c.ID] = true
	}
	knownToggle := map[string]bool{}
	for _, t := range doc.Toggles {
		knownToggle[t.ID] = true
	}

	seenKey := map[string]bool{} // keys already used
	seenID := map[string]bool{}  // candidate and toggle ids already used
	var problems []string
	features := make([]scan.Feature, 0, len(parsed.Features))
	for _, f := range parsed.Features {
		key := f.Key
		candidates := dedupe(f.Candidates)
		toggles := dedupe(f.Toggles)
		if !keyPattern.MatchString(key) {
			problems = append(problems, fmt.Sprintf("bad key %q: want ^[a-z][a-z0-9-]{0,40}$", key))
		}
		if seenKey[key] {
			problems = append(problems, fmt.Sprintf("duplicate key %q", key))
		} else {
			seenKey[key] = true
		}
		for _, id := range candidates {
			if !knownCandidate[id] {
				problems = append(problems, fmt.Sprintf("unknown candidate %q", id))
			} else if seenID[id] {
				problems = append(problems, fmt.Sprintf("%q is in two features", id))
			} else {
				seenID[id] = true
			}
		}
		for _, id := range toggles {
			if !knownToggle[id] {
				problems = append(problems, fmt.Sprintf("unknown toggle %q", id))
			} else if seenID[id] {
				problems = append(problems, fmt.Sprintf("%q is in two features", id))
			} else {
				seenID[id] = true
			}
		}
		if len(candidates) == 0 && len(toggles) == 0 {
			problems = append(problems, fmt.Sprintf("feature %q names no candidate or toggle", key))
		}
		features = append(features, scan.Feature{
			Key:         key,
			Description: oneLine(f.Description),
			Candidates:  candidates,
			Toggles:     toggles,
		})
	}
	sort.Slice(features, func(i, j int) bool { return features[i].Key < features[j].Key })
	return features, problems
}

// dedupe sorts the ids and keeps each once. The result is nil-free: an
// empty list is an empty slice, so it serializes as [].
func dedupe(ids []string) []string {
	out := make([]string, 0, len(ids))
	seen := map[string]bool{}
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// oneLine puts a description on one line: runs of spaces and newlines
// become one space (spec 7.3).
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
