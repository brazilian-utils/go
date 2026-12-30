// Package vin validates a Vehicle Identification Number (chassi).
package vin

import (
	"regexp"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

const vinSize = 17

var vinRegex = regexp.MustCompile(`^[0-9A-Za-z]{17}$`)

var transliteration = map[byte]int{
	'A': 1, 'B': 2, 'C': 3, 'D': 4, 'E': 5, 'F': 6, 'G': 7, 'H': 8,
	'J': 1, 'K': 2, 'L': 3, 'M': 4, 'N': 5, 'P': 7, 'R': 9,
	'S': 2, 'T': 3, 'U': 4, 'V': 5, 'W': 6, 'X': 7, 'Y': 8, 'Z': 9,
}

var weights = [vinSize]int{8, 7, 6, 5, 4, 3, 2, 10, 0, 9, 8, 7, 6, 5, 4, 3, 2}

// IsValidOptions controls IsValid.
type IsValidOptions struct {
	// CheckDigit also enforces the North American rules (49 CFR 565.15):
	// the check digit at position 9 and a model year, at position 10, other
	// than U, Z and 0. A Brazilian VIN does not have to follow them.
	CheckDigit bool
}

// IsValid validates a VIN (chassi): 17 letters and digits, none of the
// excluded letters I, O and Q, case-insensitive. Whitespace around it is
// ignored. A VIN whose characters are all the same is rejected. The check
// digit is only verified with IsValidOptions.CheckDigit.
func IsValid(value string, opts ...IsValidOptions) bool {
	trimmed := helpers.TrimSpace(value)
	if !vinRegex.MatchString(trimmed) {
		return false
	}
	vin := strings.ToUpper(trimmed)
	if allSame(vin) {
		return false
	}

	sum := 0
	for i := 0; i < vinSize; i++ {
		v, ok := charValue(vin[i])
		if !ok {
			return false
		}
		sum += v * weights[i]
	}
	if len(opts) == 0 || !opts[0].CheckDigit {
		return true
	}

	if strings.IndexByte("UZ0", vin[9]) >= 0 {
		return false
	}
	expected := byte('0' + sum%11)
	if sum%11 == 10 {
		expected = 'X'
	}
	return vin[8] == expected
}

func charValue(c byte) (int, bool) {
	if c >= '0' && c <= '9' {
		return int(c - '0'), true
	}
	if v, ok := transliteration[c]; ok {
		return v, true
	}
	return 0, false
}

func allSame(s string) bool {
	for i := 1; i < len(s); i++ {
		if s[i] != s[0] {
			return false
		}
	}
	return true
}
