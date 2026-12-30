package helpers

import (
	"fmt"
	"regexp"
	"strings"
)

var maskSeparatorsRegex = regexp.MustCompile(Separators)

// DigitGroupsRegexp accepts digits written in groups of the given sizes,
// with Separators between the groups and whitespace around the value.
func DigitGroupsRegexp(sizes ...int) *regexp.Regexp {
	groups := make([]string, len(sizes))
	for i, size := range sizes {
		groups[i] = fmt.Sprintf(`\d{%d}`, size)
	}
	return regexp.MustCompile(`^[` + Whitespace + `]*` + strings.Join(groups, Separators) + `[` + Whitespace + `]*$`)
}

// RemoveSeparators removes the Separators of a value, wherever they are.
func RemoveSeparators(value string) string {
	return maskSeparatorsRegex.ReplaceAllString(value, "")
}

// IsRepeated verifies if a string has only one distinct character.
func IsRepeated(value string) bool {
	return value != "" && strings.Count(value, value[:1]) == len(value)
}

// Obfuscate replaces the characters of a masked value that are at the
// position of a '*' of the pattern.
func Obfuscate(masked, pattern string) string {
	b := []byte(masked)
	for i := range b {
		if pattern[i] == '*' {
			b[i] = '*'
		}
	}
	return string(b)
}
