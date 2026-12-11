package cli

import (
	"flag"
	"testing"
)

func TestAdoptSubject(t *testing.T) {
	cases := []struct {
		names []string
		want  string
	}{
		{[]string{"FEATURE_X"}, "feat(flags): adopt FEATURE_X as a feature flag"},
		{[]string{"A", "B"}, "feat(flags): adopt A, B as feature flags"},
		{[]string{"A", "B", "C"}, "feat(flags): adopt A, B, C as feature flags"},
	}
	for _, c := range cases {
		if got := adoptSubject(c.names); got != c.want {
			t.Errorf("adoptSubject(%v) = %q, want %q", c.names, got, c.want)
		}
	}
}

func TestAdoptFlags(t *testing.T) {
	opts := &adoptOptions{}
	fs := flag.NewFlagSet("adopt", flag.ContinueOnError)
	adoptFlags(fs, opts)
	for _, name := range []string{"dir", "key", "all", "no-verify", "no-commit", "allow-dirty"} {
		if fs.Lookup(name) == nil {
			t.Errorf("flag -%s not registered", name)
		}
	}
	if err := fs.Parse([]string{"--key", "x", "--all"}); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !opts.all || opts.key.value != "x" || opts.noVerify || opts.noCommit || opts.allowDirty {
		t.Errorf("options after parse: %+v", opts)
	}
}
