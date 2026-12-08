// Package rewrite edits module source files at the node positions reported
// by scan: it splices replacement text into the original bytes, back to
// front, then formats (spec 9.3).
package rewrite

import (
	"fmt"
	"sort"
)

// Edit replaces src[Off:End] with New. Off and End are byte offsets into the
// same source text; an Edit must not overlap any other Edit.
type Edit struct {
	Off int
	End int
	New string
}

// ApplyEdits applies the edits to src, back to front, and returns the new
// bytes. It errors if an edit is out of range or overlaps another.
func ApplyEdits(src []byte, edits []Edit) ([]byte, error) {
	sorted := make([]Edit, len(edits))
	copy(sorted, edits)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Off != sorted[j].Off {
			return sorted[i].Off > sorted[j].Off
		}
		return sorted[i].End > sorted[j].End
	})

	for i, e := range sorted {
		if e.Off < 0 || e.End < e.Off || e.End > len(src) {
			return nil, fmt.Errorf("edit out of range: [%d,%d) in %d bytes", e.Off, e.End, len(src))
		}
		// sorted is descending by Off, so sorted[i-1] starts at or after e;
		// they overlap iff it starts before e ends.
		if i > 0 && sorted[i-1].Off < e.End {
			return nil, fmt.Errorf(
				"overlapping edits: [%d,%d) and [%d,%d)",
				sorted[i-1].Off, sorted[i-1].End, e.Off, e.End)
		}
	}

	// sorted[0] has the largest Off: apply back to front, index 0 first.
	out := string(src)
	for i := 0; i < len(sorted); i++ {
		e := sorted[i]
		out = out[:e.Off] + e.New + out[e.End:]
	}
	return []byte(out), nil
}
