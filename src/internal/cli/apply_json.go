package cli

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/scan"
)

// applyJSON is the --json document apply prints in place of its human
// lines (spec 6.5 Output, spec 4). The struct field order is the
// document's field order.
type applyJSON struct {
	Schema    string          `json:"schema"`
	Flags     []applyJSONFlag `json:"flags"`
	Generated []string        `json:"generated"`
	Bootstrap []string        `json:"bootstrap"`
	Verified  bool            `json:"verified"`
	Branch    string          `json:"branch"`
	Commit    string          `json:"commit"`
}

type applyJSONFlag struct {
	Key   string          `json:"key"`
	Sites []applyJSONSite `json:"sites"`
}

type applyJSONSite struct {
	ID   string `json:"id"`
	File string `json:"file"`
	Line int    `json:"line"`
}

// buildApplyJSON assembles apply's --json document (spec 6.5 Output).
// flags lists each key with the candidate sites apply gated for it, in
// file-then-line order (the gated lines' order); generated and bootstrap
// are the module-relative paths apply wrote, in their print order;
// verified, branch and commit describe steps 7-8 (false/empty where
// skipped or no-op). Empty generated or bootstrap lists print as [].
func buildApplyJSON(doc *scan.ScanDoc, keys []string, candIDs map[string][]string, generated, bootstrap []string, verified bool, branch, commit string) ([]byte, error) {
	byID := map[string]scan.Candidate{}
	for _, c := range doc.Candidates {
		byID[c.ID] = c
	}

	flags := make([]applyJSONFlag, 0, len(keys))
	for _, key := range keys {
		sites := make([]applyJSONSite, 0, len(candIDs[key]))
		for _, id := range candIDs[key] {
			c, ok := byID[id]
			if !ok {
				return nil, fmt.Errorf("candidate %q is not in the fresh scan", id)
			}
			sites = append(sites, applyJSONSite{ID: c.ID, File: c.File, Line: c.Line})
		}
		sort.Slice(sites, func(a, b int) bool {
			if sites[a].File != sites[b].File {
				return sites[a].File < sites[b].File
			}
			return sites[a].Line < sites[b].Line
		})
		flags = append(flags, applyJSONFlag{Key: key, Sites: sites})
	}

	if generated == nil {
		generated = []string{}
	}
	if bootstrap == nil {
		bootstrap = []string{}
	}
	return json.Marshal(applyJSON{
		Schema:    "flagwire.apply/v1",
		Flags:     flags,
		Generated: generated,
		Bootstrap: bootstrap,
		Verified:  verified,
		Branch:    branch,
		Commit:    commit,
	})
}
