package scan

import (
	"sort"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/config"
	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/load"
)

// BuildDoc assembles the full scan document for a loaded module: toggles,
// route and job candidates, and flags in use (spec 6.3, 7.1). Every list is
// present even when empty. A bad flagwire.toml is returned as is (spec 5.1)
// before any finding is made.
func BuildDoc(dir string, mod *load.Module) (ScanDoc, error) {
	if _, err := config.Load(dir); err != nil {
		return ScanDoc{}, err
	}
	skip := flagsPackageSkip(dir, mod)
	toggles := append(envToggles(mod, skip), flagToggles(mod, skip)...)
	candidates := append(routeCandidates(mod, skip), jobCandidates(mod, skip)...)
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].ID < candidates[j].ID })
	return ScanDoc{
		Schema:     "flagwire.scan/v1",
		Module:     mod.Path,
		Toggles:    toggles,
		Candidates: candidates,
		Flags:      flagUses(dir, mod, skip),
	}, nil
}

// envToggles returns the environment toggles in mod's files. skip may drop
// whole packages (the flagwire flags package).
func envToggles(mod *load.Module, skip func(f load.File) bool) []Toggle {
	byID := map[string]*Toggle{}
	for i := range mod.Files {
		f := &mod.Files[i]
		if isGenerated(f.File) || (skip != nil && skip(*f)) {
			continue
		}
		for _, r := range findEnvReads(f) {
			id := "env:" + r.name
			t := byID[id]
			if t == nil {
				t = &Toggle{ID: id, Kind: "env", Name: r.name}
				byID[id] = t
			}
			t.Boolean = t.Boolean || envIsBoolean(f, r)
			addVia(t, r.via)
			t.Reads = append(t.Reads, Read{
				File: f.RelPath,
				Line: f.Fset.Position(r.call.Pos()).Line,
				Fn:   fnLabel(f, r.call),
				Via:  r.via,
			})
		}
	}
	return finishToggles(byID)
}

func addVia(t *Toggle, via string) {
	for _, v := range t.Via {
		if v == via {
			return
		}
	}
	t.Via = append(t.Via, via)
}

// finishToggles sorts vias and reads and returns the toggles sorted by id.
func finishToggles(byID map[string]*Toggle) []Toggle {
	out := make([]Toggle, 0, len(byID))
	for _, t := range byID {
		sort.Strings(t.Via)
		sort.Slice(t.Reads, func(i, j int) bool {
			if t.Reads[i].File != t.Reads[j].File {
				return t.Reads[i].File < t.Reads[j].File
			}
			return t.Reads[i].Line < t.Reads[j].Line
		})
		out = append(out, *t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// flagsPackageSkip returns a predicate that drops files belonging to the
// module's own flags package, named by flagwire.toml (spec 6.3). It is nil
// when there is no flagwire.toml or no flags_package line in it.
func flagsPackageSkip(dir string, mod *load.Module) func(f load.File) bool {
	importPath := flagsPackageImport(dir, mod)
	if importPath == "" {
		return nil
	}
	return func(f load.File) bool { return f.PkgPath == importPath }
}
