package helpers

import (
	"fmt"
	"regexp"
	"strings"
)

// Whitespace has the regular expression ranges of the characters JavaScript
// reads as whitespace, for use inside a class.
const Whitespace = `\s\v\p{Z}\x{FEFF}`

// MaskSeparators is the regular expression class of the usual mask
// separators (Whitespace, '.', '-' and '/'), any number of them.
const MaskSeparators = `[` + Whitespace + `.\-/]*`

var maskSeparatorsRegex = regexp.MustCompile(MaskSeparators)

// DigitGroupsRegexp accepts digits written in groups of the given sizes,
// with MaskSeparators between the groups and whitespace around the value.
func DigitGroupsRegexp(sizes ...int) *regexp.Regexp {
	groups := make([]string, len(sizes))
	for i, size := range sizes {
		groups[i] = fmt.Sprintf(`\d{%d}`, size)
	}
	return regexp.MustCompile(`^[` + Whitespace + `]*` + strings.Join(groups, MaskSeparators) + `[` + Whitespace + `]*$`)
}

// RemoveSeparators removes the MaskSeparators of a value, wherever they are.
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
