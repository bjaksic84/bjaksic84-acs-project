package cli

import (
	"encoding/json"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/manifest"
)

// applyManifest performs step 2 of spec 6.5 and 6.7's manifest work: for
// every key that the manifest does not have yet, add it with flagType
// boolean, the given defaultValue, and the key's description. apply passes
// true (6.4 rule 5); adopt passes false (6.7).
func applyManifest(dir string, b *backup, m *manifest.Manifest, defaultValue bool, descs map[string]string) error {
	if m.Flags == nil {
		m.Flags = map[string]json.RawMessage{}
	}
	changed := false
	for key, desc := range descs {
		if _, ok := m.Flags[key]; ok {
			continue
		}
		raw, err := manifest.NewFlag("boolean", defaultValue, desc)
		if err != nil {
			return err
		}
		m.Flags[key] = raw
		changed = true
	}
	if !changed {
		return nil
	}
	if err := b.record(manifest.Path(dir)); err != nil {
		return err
	}
	return m.Write(dir)
}
