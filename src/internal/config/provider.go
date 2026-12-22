package config

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"
)

// providersKey matches a top-level `providers` key line: optional
// indentation, the key, whitespace, `=`, then the value. A key such as
// `providers2` does not match, and a commented line never does.
var providersKey = regexp.MustCompile(`^(\s*)providers(\s*=\s*)(.*)$`)

// flagsPackageKey matches the top-level `flags_package` key line.
var flagsPackageKey = regexp.MustCompile(`^\s*flags_package\s*=`)

// keyOffset returns, for a providersKey match, the index in the line where
// the value (group 3) starts.
func keyOffset(m []string) int {
	return len(m[1]) + len("providers") + len(m[2])
}

// AddProvider returns a copy of data (the raw flagwire.toml bytes) with name
// appended to the top-level providers array, changing only that value
// (spec 5.1): comments, key order and the commented [llm] block stay as
// they are. When the file has no providers key, the line
// `providers = ["env", name]` is added after the flags_package line. The
// result is parsed to confirm it lists name.
func AddProvider(data []byte, name string) ([]byte, error) {
	var original Config
	if err := toml.Unmarshal(data, &original); err != nil {
		return nil, fmt.Errorf("flagwire.toml: %w", err)
	}

	lines := strings.Split(string(data), "\n")

	// firstTable is the index of the first line that opens a table; a
	// commented line does not open one.
	firstTable := len(lines)
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), "[") {
			firstTable = i
			break
		}
	}

	// Find the top-level providers key and where its array closes.
	keyIdx, endIdx, closePos := -1, -1, -1
	var keyMatch []string
	joined := ""
	for i := 0; i < firstTable; i++ {
		m := providersKey.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		keyIdx, keyMatch = i, m
		value := m[3]
		if closePos = bracketEnd(value); closePos >= 0 {
			endIdx = i
		} else {
			// The array continues on the following top-level lines.
			joined = value
			for j := i + 1; j < firstTable; j++ {
				joined += "\n" + lines[j]
				if closePos = bracketEnd(joined); closePos >= 0 {
					endIdx = j
					break
				}
			}
		}
		if endIdx < 0 {
			return nil, fmt.Errorf("flagwire.toml: the providers array does not close before the first table")
		}
		break
	}

	if keyIdx >= 0 {
		// Replace the array, one line or several, keeping the comment
		// after the closing bracket.
		value := keyMatch[3]
		openInValue := strings.Index(value, "[")
		offset := keyOffset(keyMatch)
		var prefix string
		if openInValue >= 0 {
			prefix = lines[keyIdx][:offset+openInValue]
		} else {
			prefix = strings.TrimRight(lines[keyIdx], " \t") + " "
		}
		var suffix string
		if endIdx == keyIdx {
			suffix = lines[endIdx][offset+closePos+1:]
		} else {
			// closePos is an index into joined (value + the lines after);
			// rebase it onto the line that holds the closing bracket.
			start := strings.LastIndex(joined[:closePos], "\n") + 1
			suffix = lines[endIdx][closePos-start+1:]
		}
		newList := append([]string(nil), original.Providers...)
		if !listContains(newList, name) {
			newList = append(newList, name)
		}
		// env is always a provider (spec 5.1): an array that lacks it gets
		// it first.
		if !listContains(newList, "env") {
			newList = append([]string{"env"}, newList...)
		}
		lines = replaceSpan(lines, keyIdx, endIdx, prefix+newArray(newList)+suffix)
	} else {
		// No providers key: add `providers = ["env", name]` after the
		// flags_package line (spec 5.1: env is always a provider).
		insertAt := -1
		for i := 0; i < firstTable; i++ {
			if flagsPackageKey.MatchString(lines[i]) {
				insertAt = i + 1
				break
			}
		}
		if insertAt < 0 {
			insertAt = firstTable
			if insertAt > 0 && strings.TrimSpace(lines[insertAt-1]) == "" {
				insertAt--
			}
		}
		lines = insertLine(lines, insertAt, "providers = "+newArray([]string{"env", name}))
	}

	result := []byte(strings.Join(lines, "\n"))
	var check Config
	if err := toml.Unmarshal(result, &check); err != nil {
		return nil, fmt.Errorf("flagwire.toml: %w", err)
	}
	if !listContains(check.Providers, name) {
		return nil, fmt.Errorf("flagwire.toml: %s is not listed in providers after adding it", name)
	}
	return result, nil
}

// bracketEnd scans text (a key's value, possibly across lines joined with
// "\n") for the `]` that closes the array opened by the first `[`,
// respecting quoted strings and comments. It returns the index of that `]`,
// or -1 when the array does not close in text.
func bracketEnd(text string) int {
	depth := 0
	var quote byte
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case quote != 0:
			if c == '\\' && quote == '"' {
				i++ // an escaped character in a basic string
			} else if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case c == '#':
			// A comment runs to the end of its line; skip it.
			for i+1 < len(text) && text[i+1] != '\n' {
				i++
			}
		case c == '[':
			depth++
		case c == ']':
			if depth > 0 {
				depth--
				if depth == 0 {
					return i
				}
			}
		}
	}
	return -1
}

// newArray renders the providers list as a TOML array value.
func newArray(providers []string) string {
	values := make([]string, len(providers))
	for i, p := range providers {
		values[i] = tomlQuoted(p)
	}
	return "[" + strings.Join(values, ", ") + "]"
}

// tomlQuoted renders s as a TOML basic (double-quoted) string.
func tomlQuoted(s string) string {
	return `"` + strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`) + `"`
}

func listContains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// replaceSpan replaces lines[keyIdx..endIdx] with a single newLine.
func replaceSpan(lines []string, keyIdx, endIdx int, newLine string) []string {
	out := make([]string, 0, len(lines)-(endIdx-keyIdx))
	out = append(out, lines[:keyIdx]...)
	out = append(out, newLine)
	out = append(out, lines[endIdx+1:]...)
	return out
}

// insertLine inserts newLine at index i of lines.
func insertLine(lines []string, i int, newLine string) []string {
	out := make([]string, 0, len(lines)+1)
	out = append(out, lines[:i]...)
	out = append(out, newLine)
	out = append(out, lines[i:]...)
	return out
}
