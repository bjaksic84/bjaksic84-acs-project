// Package gen renders the flags package that flagwire generates into a
// module (spec 8). The templates are embedded text/template files; the
// rendered files are exact up to gofmt, which Render applies.
package gen

import (
	"bytes"
	"embed"
	"fmt"
	"go/format"
	"go/token"
	"sort"
	"strings"
	"text/template"
	"unicode"
)

//go:embed templates
var templatesFS embed.FS

var (
	flagsTmpl = parseTemplate("flags.go.tmpl")
	setupTmpl = parseTemplate("setup.go.tmpl")
	ofrepTmpl = parseTemplate("setup_ofrep.go.tmpl")
)

// parseTemplate reads an embedded template file and parses it into a
// template named after the file's base name.
func parseTemplate(name string) *template.Template {
	b, err := templatesFS.ReadFile("templates/" + name)
	if err != nil {
		panic(fmt.Sprintf("read embedded template %s: %v", name, err))
	}
	return template.Must(template.New(name).Parse(string(b)))
}

// Flag is one entry of the flags.json manifest (spec 5.2) as far as
// generation needs it: the key and its description.
type Flag struct {
	Key         string
	Description string
}

// ConstName derives the Go constant name for a flag key (spec 8.1): the key
// is split on '-', the first letter of each non-empty part is upper-cased
// and the parts are joined: "admin" → "Admin", "qr-code" → "QrCode".
func ConstName(key string) string {
	var b strings.Builder
	for _, part := range strings.Split(key, "-") {
		if part == "" {
			continue
		}
		runes := []rune(part)
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}
	return b.String()
}

// ValidateKeys reports the first problem with the manifest's keys, in byte
// order (spec 8): a key that can't name an exported Go constant, or two
// keys that name the same constant.
func ValidateKeys(keys []string) error {
	sorted := append([]string(nil), keys...)
	sort.Strings(sorted)
	consts := map[string]string{} // constant name -> first key (byte order) that names it
	for _, key := range sorted {
		name := ConstName(key)
		if name == "" || !token.IsIdentifier(name) || !token.IsExported(name) {
			return fmt.Errorf("flag key %q can't name a Go constant; choose another key", key)
		}
		if earlier, ok := consts[name]; ok {
			return fmt.Errorf("flag keys %q and %q both name the constant %s; choose another key", earlier, key, name)
		}
		consts[name] = key
	}
	return nil
}

// EnvName derives the environment variable name for a flag key (spec 8.2):
// envPrefix plus the key in upper case with '-' as '_': "qr-code" with
// prefix "FLAG_" → "FLAG_QR_CODE".
func EnvName(key, envPrefix string) string {
	return envPrefix + strings.ToUpper(strings.ReplaceAll(key, "-", "_"))
}

type constLine struct {
	Name        string
	QuotedKey   string
	Description string
}

type envLine struct {
	Name      string
	QuotedEnv string
}

// sortedByKey copies flags and sorts them by key in byte order (spec 9.4).
func sortedByKey(flags []Flag) []Flag {
	out := append([]Flag(nil), flags...)
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// RenderFlagsGo renders flags.go from the manifest's flags (spec 8.1): one
// constant per key, sorted by key, in one parenthesised block even when there
// is only one, each with its description as a trailing comment.
func RenderFlagsGo(flags []Flag) ([]byte, error) {
	sorted := sortedByKey(flags)
	lines := make([]constLine, 0, len(sorted))
	for _, f := range sorted {
		lines = append(lines, constLine{
			Name:        ConstName(f.Key),
			QuotedKey:   fmt.Sprintf("%q", f.Key),
			Description: oneLine(f.Description),
		})
	}
	return render(flagsTmpl, lines)
}

// RenderSetupGo renders setup.go from the manifest's flags and the
// environment variable prefix from flagwire.toml (spec 8.2): envNames maps
// each constant to envPrefix plus the key in upper case with '-' as '_'.
func RenderSetupGo(flags []Flag, envPrefix string) ([]byte, error) {
	sorted := sortedByKey(flags)
	lines := make([]envLine, 0, len(sorted))
	for _, f := range sorted {
		lines = append(lines, envLine{
			Name:      ConstName(f.Key),
			QuotedEnv: fmt.Sprintf("%q", EnvName(f.Key, envPrefix)),
		})
	}
	return render(setupTmpl, lines)
}

// RenderOFREPGo renders setup_ofrep.go (spec 8.3), which is written only when
// ofrep is one of the providers in flagwire.toml.
func RenderOFREPGo() ([]byte, error) {
	return render(ofrepTmpl, nil)
}

// oneLine turns every line break in s — \n, \r\n or \r — into a space
// (spec 8.1), so a description never spans lines in the const comment.
func oneLine(s string) string {
	return strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(s)
}

// render executes the template and formats the result with go/format.
func render(tmpl *template.Template, data any) ([]byte, error) {
	var b bytes.Buffer
	if err := tmpl.Execute(&b, data); err != nil {
		return nil, fmt.Errorf("render template: %w", err)
	}
	src, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("gofmt generated file: %w", err)
	}
	return src, nil
}
