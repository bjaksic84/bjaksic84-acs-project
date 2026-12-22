package config

import (
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func TestAddProvider(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		want    string
		wantErr string
	}{
		{
			name: "single-line array with comments",
			file: `module = "shop"
flags_package = "internal/flags"
manifest = "flags.json"
# The providers that flagwire knows about.
providers = ["env"]

[llm]
commands = ["echo ok"]
`,
			want: `module = "shop"
flags_package = "internal/flags"
manifest = "flags.json"
# The providers that flagwire knows about.
providers = ["env", "ofrep"]

[llm]
commands = ["echo ok"]
`,
		},
		{
			name: "trailing comment after the array",
			file: "module = \"shop\"\nflags_package = \"internal/flags\"\nproviders = [\"env\"] # current list\n",
			want: "module = \"shop\"\nflags_package = \"internal/flags\"\nproviders = [\"env\", \"ofrep\"] # current list\n",
		},
		{
			name: "multi-line array",
			file: `module = "shop"
flags_package = "internal/flags"
providers = [
	"env",
	"db",
]

[llm]
commands = []
`,
			want: `module = "shop"
flags_package = "internal/flags"
providers = ["env", "db", "ofrep"]

[llm]
commands = []
`,
		},
		{
			name: "missing providers key",
			file: "module = \"shop\"\nflags_package = \"internal/flags\"\nmanifest = \"flags.json\"\n[llm]\ncommands = []\n",
			want: "module = \"shop\"\nflags_package = \"internal/flags\"\nproviders = [\"env\", \"ofrep\"]\nmanifest = \"flags.json\"\n[llm]\ncommands = []\n",
		},
		{
			name: "missing providers key, no flags_package line",
			file: "module = \"shop\"\nmanifest = \"flags.json\"\n[llm]\ncommands = []\n",
			want: "module = \"shop\"\nmanifest = \"flags.json\"\nproviders = [\"env\", \"ofrep\"]\n[llm]\ncommands = []\n",
		},
		{
			name: "commented providers line is not the key",
			file: "module = \"shop\"\nflags_package = \"internal/flags\"\n# providers = [\"env\"]\n[llm]\ncommands = []\n",
			want: "module = \"shop\"\nflags_package = \"internal/flags\"\nproviders = [\"env\", \"ofrep\"]\n# providers = [\"env\"]\n[llm]\ncommands = []\n",
		},
		{
			name: "already lists the name, unchanged",
			file: "module = \"shop\"\nflags_package = \"internal/flags\"\nproviders = [\"env\", \"ofrep\"]\n",
			want: "module = \"shop\"\nflags_package = \"internal/flags\"\nproviders = [\"env\", \"ofrep\"]\n",
		},
		{
			name: "array continues after a comment line",
			file: "module = \"shop\"\nproviders = [\n\t\"env\",\n] # done\n",
			want: "module = \"shop\"\nproviders = [\"env\", \"ofrep\"] # done\n",
		},
		{
			name: "empty array gets env first",
			file: "module = \"shop\"\nflags_package = \"internal/flags\"\nproviders = []\n",
			want: "module = \"shop\"\nflags_package = \"internal/flags\"\nproviders = [\"env\", \"ofrep\"]\n",
		},
		{
			name:    "bad TOML in the input",
			file:    "providers = [\"env\"\n",
			wantErr: "flagwire.toml:",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := AddProvider([]byte(tc.file), "ofrep")
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("AddProvider returned no error, got %q", string(got))
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("error %q does not contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("AddProvider: %v", err)
			}
			if string(got) != tc.want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, tc.want)
			}
			var c Config
			if err := toml.Unmarshal(got, &c); err != nil {
				t.Fatalf("result does not parse: %v", err)
			}
			if !listContains(c.Providers, "ofrep") {
				t.Fatalf("providers %v does not list ofrep", c.Providers)
			}
		})
	}
}
