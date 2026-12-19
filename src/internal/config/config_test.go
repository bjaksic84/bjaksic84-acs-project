package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadMissingFile(t *testing.T) {
	cfg, err := Load(t.TempDir())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !reflect.DeepEqual(cfg, Config{}) {
		t.Fatalf("missing file must give a zero Config, got %+v", cfg)
	}
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		want    Config
		wantErr bool
	}{
		{
			name: "minimal template",
			file: "module = \"shop\"\nflags_package = \"internal/flags\"\nmanifest = \"flags.json\"\nproviders = [\"env\"]\n",
			want: Config{
				Module:       "shop",
				FlagsPackage: "internal/flags",
				Manifest:     "flags.json",
				Providers:    []string{"env"},
			},
		},
		{
			name: "no spaces and single quotes",
			file: "module='shop'\nflags_package='internal/flags'\n",
			want: Config{
				Module:       "shop",
				FlagsPackage: "internal/flags",
			},
		},
		{
			name: "comment after value",
			file: "manifest = \"flags.json\"  # the manifest\n",
			want: Config{Manifest: "flags.json"},
		},
		{
			name: "multi-line commands array",
			file: `[verify]
commands = [
	"go build ./...",
	"go test ./...",
]
`,
			want: Config{Verify: Verify{Commands: &[]string{"go build ./...", "go test ./..."}}},
		},
		{
			name: "commands with commas on one line",
			file: `[verify]
commands = ["go build ./...", "go test ./...", "false"]
`,
			want: Config{Verify: Verify{Commands: &[]string{"go build ./...", "go test ./...", "false"}}},
		},
		{
			name: "explicit empty commands",
			file: "[verify]\ncommands = []\n",
			want: Config{Verify: Verify{Commands: &[]string{}}},
		},
		{
			name: "llm table",
			file: "[llm]\nbase_url = \"http://127.0.0.1:1234/v1\"\nmodel = \"local\"\n",
			want: Config{LLM: &LLM{BaseURL: "http://127.0.0.1:1234/v1", Model: "local"}},
		},
		{
			name:    "unparseable",
			file:    "commands = [\n",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, "flagwire.toml", tt.file)
			cfg, err := Load(dir)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Load: want error, got %+v", cfg)
				}
				return
			}
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if !reflect.DeepEqual(cfg, tt.want) {
				t.Fatalf("Load = %+v, want %+v", cfg, tt.want)
			}
		})
	}
}

func TestLoadErrorPrefix(t *testing.T) {
	// Spec 5.1: a bad flagwire.toml fails every command that reads it with
	// `flagwire: flagwire.toml: <the parser's message>`; Load carries the
	// message after `flagwire.toml:` so callers print it as is.
	tests := []struct {
		name string
		file string
	}{
		{name: "unparseable", file: "commands = [\n"},
		{name: "wrong type", file: "module = 42\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, "flagwire.toml", tt.file)
			_, err := Load(dir)
			if err == nil {
				t.Fatal("Load: want error")
			}
			if !strings.HasPrefix(err.Error(), "flagwire.toml:") {
				t.Fatalf("error = %q, want it to start with %q", err, "flagwire.toml:")
			}
		})
	}
}

func TestVerifyCommands(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
		want []string
		ok   bool
	}{
		{"no verify table", Config{}, nil, false},
		{"empty list", Config{Verify: Verify{Commands: &[]string{}}}, []string{}, true},
		{"two commands", Config{Verify: Verify{Commands: &[]string{"a", "b"}}}, []string{"a", "b"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.cfg.VerifyCommands()
			if !reflect.DeepEqual(got, tt.want) || ok != tt.ok {
				t.Fatalf("VerifyCommands = %v, %v; want %v, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestEmptyVerifyEntry(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
		want bool
	}{
		{"no commands", Config{}, false},
		{"empty list", Config{Verify: Verify{Commands: &[]string{}}}, false},
		{"plain", Config{Verify: Verify{Commands: &[]string{"go build ./..."}}}, false},
		{"empty entry", Config{Verify: Verify{Commands: &[]string{"", "false"}}}, true},
		{"blank entry", Config{Verify: Verify{Commands: &[]string{"  "}}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.EmptyVerifyEntry(); got != tt.want {
				t.Fatalf("EmptyVerifyEntry = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOFREP(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
		want bool
	}{
		{"env only", Config{Providers: []string{"env"}}, false},
		{"with ofrep", Config{Providers: []string{"env", "ofrep"}}, true},
		{"none", Config{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.OFREP(); got != tt.want {
				t.Fatalf("OFREP = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestModelConfigured(t *testing.T) {
	t.Run("llm table present", func(t *testing.T) {
		cfg := Config{LLM: &LLM{}}
		if !cfg.ModelConfigured() {
			t.Fatal("want configured")
		}
	})
	t.Run("no llm, no env", func(t *testing.T) {
		t.Setenv("FLAGWIRE_LLM_BASE_URL", "")
		if (Config{}).ModelConfigured() {
			t.Fatal("want not configured")
		}
	})
	t.Run("env var set", func(t *testing.T) {
		t.Setenv("FLAGWIRE_LLM_BASE_URL", "http://127.0.0.1:1234/v1")
		if !(Config{}).ModelConfigured() {
			t.Fatal("want configured")
		}
	})
}
