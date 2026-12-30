package scan

import (
	"sort"
	"strconv"
	"strings"
)

// Feature is one proposed feature (spec 6.4): a key, a description and the
// candidate and toggle ids that group into it.
type Feature struct {
	Key         string   `json:"key"`
	Description string   `json:"description"`
	Candidates  []string `json:"candidates"`
	Toggles     []string `json:"toggles"`
}

// ProposalsDoc is the JSON document printed by `flagwire propose --json` and
// written to .flagwire/proposals.json (spec 6.4).
type ProposalsDoc struct {
	Schema   string    `json:"schema"`
	Source   string    `json:"source"`
	Model    string    `json:"model,omitempty"`
	Features []Feature `json:"features"`
}

// leftOutSegments are first path segments that never become a feature
// (spec 6.4, rule 1).
var leftOutSegments = map[string]bool{
	"static": true, "assets": true, "healthz": true, "livez": true,
	"readyz": true, "metrics": true, "version": true, "favicon.ico": true,
}

// ProposeHeuristic groups a scan document's route candidates and boolean env
// toggles into features (spec 6.4, heuristic). Source is "heuristic".
func ProposeHeuristic(doc ScanDoc) ProposalsDoc {
	type acc struct {
		candidates []string
		toggleIDs  []string
		jobTargets []string
		firstSegs  map[string]bool
	}
	feats := map[string]*acc{}
	get := func(key string) *acc {
		a := feats[key]
		if a == nil {
			a = &acc{candidates: []string{}, toggleIDs: []string{}, jobTargets: []string{}, firstSegs: map[string]bool{}}
			feats[key] = a
		}
		return a
	}

	// Route candidates group by the first path segment (rule 1).
	for _, c := range doc.Candidates {
		if c.Kind != "route" {
			continue
		}
		seg := firstSegment(c.Path)
		if seg == "" || strings.Contains(seg, "{") || leftOutSegments[seg] {
			continue
		}
		key := Slug(seg)
		if key == "" {
			continue // an empty key can't name a flag (spec 6.4, rule 4)
		}
		a := get(key)
		a.candidates = append(a.candidates, c.ID)
		a.firstSegs[seg] = true
	}

	// Each named job is its own feature, keyed by the slug of its target's
	// part after its last dot (rule 2); anonymous jobs are left out.
	for _, c := range doc.Candidates {
		if c.Kind != "job" || c.Anonymous {
			continue
		}
		key := Slug(lastDotPart(c.Target))
		if key == "" {
			continue // an empty key can't name a flag (spec 6.4, rule 4)
		}
		a := get(key)
		a.candidates = append(a.candidates, c.ID)
		a.jobTargets = append(a.jobTargets, c.Target)
	}

	// Each boolean env toggle is its own feature, keyed by its cleaned name
	// (rules 3 and 4).
	for _, t := range doc.Toggles {
		if t.Kind != "env" || !t.Boolean {
			continue
		}
		key := Slug(cleanToggleName(t.Name))
		if key == "" {
			continue // an empty key can't name a flag (spec 6.4, rule 4)
		}
		a := get(key)
		a.toggleIDs = append(a.toggleIDs, t.ID)
	}

	keys := make([]string, 0, len(feats))
	for k := range feats {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	out := ProposalsDoc{Schema: "flagwire.proposals/v1", Source: "heuristic", Features: []Feature{}}
	for _, k := range keys {
		a := feats[k]
		cands := append([]string{}, a.candidates...)
		sort.Strings(cands)
		togs := append([]string{}, a.toggleIDs...)
		sort.Strings(togs)
		nRoutes := 0
		for _, id := range cands {
			if !strings.HasPrefix(id, "job:") {
				nRoutes++
			}
		}
		out.Features = append(out.Features, Feature{
			Key:         k,
			Description: describeFeature(a.firstSegs, nRoutes, a.jobTargets, togs),
			Candidates:  cands,
			Toggles:     togs,
		})
	}
	return out
}

// Describe builds a description as in 6.4 rule 5 for the given route paths,
// job targets and toggle ids. apply's --key form uses it for the candidates
// it gates (spec 6.5).
func Describe(paths []string, jobTargets []string, toggleIDs []string) string {
	firstSegs := map[string]bool{}
	for _, p := range paths {
		if seg := firstSegment(p); seg != "" {
			firstSegs[seg] = true
		}
	}
	return describeFeature(firstSegs, len(paths), jobTargets, toggleIDs)
}

// describeFeature builds a feature's description (spec 6.4, rule 5): the
// routes part, then the jobs part, then the toggles part, joined with "; ".
func describeFeature(firstSegs map[string]bool, nRoutes int, jobTargets []string, toggleIDs []string) string {
	var parts []string
	if nRoutes > 0 {
		parts = append(parts, routesPart(firstSegs, nRoutes))
	}
	if len(jobTargets) > 0 {
		parts = append(parts, jobsPart(jobTargets))
	}
	if len(toggleIDs) > 0 {
		parts = append(parts, togglesPart(toggleIDs))
	}
	return strings.Join(parts, "; ")
}

// routesPart renders the routes part of a description: "Routes under /S
// (N routes)" when every route shares one first segment S, or "N routes"
// otherwise.
func routesPart(firstSegs map[string]bool, n int) string {
	plural := " routes"
	if n == 1 {
		plural = " route"
	}
	if len(firstSegs) == 1 {
		for s := range firstSegs {
			return "Routes under /" + s + " (" + strconv.Itoa(n) + plural + ")"
		}
	}
	return strconv.Itoa(n) + plural
}

// jobsPart renders the jobs part of a description: "Background job TARGET"
// for one job, "N background jobs" for several (spec 6.4, rule 5).
func jobsPart(jobTargets []string) string {
	if len(jobTargets) == 1 {
		return "Background job " + jobTargets[0]
	}
	return strconv.Itoa(len(jobTargets)) + " background jobs"
}

// lastDotPart returns the part after the last dot of a job target
// (spec 6.4, rule 2).
func lastDotPart(target string) string {
	if i := strings.LastIndexByte(target, '.'); i >= 0 {
		return target[i+1:]
	}
	return target
}

// togglesPart renders the toggles part of a description: "Existing toggle
// NAME" or "Existing toggles A, B", names in toggle-id order.
func togglesPart(toggleIDs []string) string {
	sorted := append([]string{}, toggleIDs...)
	sort.Strings(sorted)
	names := make([]string, 0, len(sorted))
	for _, id := range sorted {
		names = append(names, strings.TrimPrefix(id, "env:"))
	}
	if len(names) == 1 {
		return "Existing toggle " + names[0]
	}
	return "Existing toggles " + strings.Join(names, ", ")
}

// firstSegment returns the first non-empty segment of a route path.
func firstSegment(path string) string {
	for _, p := range strings.Split(path, "/") {
		if p != "" {
			return p
		}
	}
	return ""
}

// cleanToggleName removes a leading FEATURE_, ENABLE_, FF_ or FLAG_ and a
// trailing _ENABLED or _ENABLE from a toggle name (spec 6.4, rule 3).
func cleanToggleName(name string) string {
	for _, p := range []string{"FEATURE_", "ENABLE_", "FF_", "FLAG_"} {
		if strings.HasPrefix(name, p) {
			name = name[len(p):]
			break
		}
	}
	for _, s := range []string{"_ENABLED", "_ENABLE"} {
		if strings.HasSuffix(name, s) {
			name = name[:len(name)-len(s)]
			break
		}
	}
	return name
}

// ToggleKey is the feature key for an environment-variable toggle name:
// spec 6.4 rules 3 and 4 (cleanToggleName, then Slug).
func ToggleKey(name string) string {
	return Slug(cleanToggleName(name))
}

// Slug turns a string into a feature key (spec 6.4, rule 4): split camelCase
// at a lower-case letter followed by an upper-case letter, lowercase, then
// collapse every run of characters outside [a-z0-9] to one "-", with no "-"
// at either end.
func Slug(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if i > 0 && isLowerASCII(s[i-1]) && isUpperASCII(s[i]) {
			b.WriteByte('-')
		}
		b.WriteByte(s[i])
	}
	return collapseRuns(strings.ToLower(b.String()))
}

// collapseRuns turns every run of characters outside [a-z0-9] in s into a
// single "-", leaving no "-" at either end.
func collapseRuns(s string) string {
	var b strings.Builder
	pending := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if isAlnumASCII(c) {
			if pending {
				b.WriteByte('-')
			}
			pending = false
			b.WriteByte(c)
		} else if b.Len() > 0 {
			pending = true
		}
	}
	return b.String()
}

func isLowerASCII(c byte) bool { return c >= 'a' && c <= 'z' }
func isUpperASCII(c byte) bool { return c >= 'A' && c <= 'Z' }
func isAlnumASCII(c byte) bool { return isLowerASCII(c) || (c >= '0' && c <= '9') }
