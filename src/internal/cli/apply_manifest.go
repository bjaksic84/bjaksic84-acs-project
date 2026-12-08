package cli

import (
	"encoding/json"

	"github.com/bjaksic84/bjaksic84-acs-project/src/internal/manifest"
)

// applyManifest performs step 2 of spec 6.5: for every key of apply that the
// manifest does not have yet, add it with flagType boolean, defaultValue
// true, and the key's description (6.4 rule 5, or 6.5's --key form).
func applyManifest(dir string, b *backup, m *manifest.Manifest, descs map[string]string) error {
	if m.Flags == nil {
		m.Flags = map[string]json.RawMessage{}
	}
	changed := false
	for key, desc := range descs {
		if _, ok := m.Flags[key]; ok {
			continue
		}
		raw, err := manifest.NewFlag("boolean", true, desc)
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
