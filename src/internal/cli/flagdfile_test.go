package cli

import "testing"

// TestFlagdPath checks flagdPath resolves a relative file under the module
// and leaves an absolute one as it is (spec 7.7).
func TestFlagdPath(t *testing.T) {
	cases := []struct {
		name string
		dir  string
		file string
		want string
	}{
		{name: "relative", dir: "/mod", file: "ops/f.json", want: "/mod/ops/f.json"},
		{name: "absolute", dir: "/mod", file: "/tmp/x.json", want: "/tmp/x.json"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := flagdPath(tc.dir, tc.file); got != tc.want {
				t.Errorf("flagdPath(%q, %q) = %q, want %q", tc.dir, tc.file, got, tc.want)
			}
		})
	}
}
