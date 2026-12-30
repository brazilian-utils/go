// Package cns formats, parses and validates a CNS (Cartão Nacional de
// Saúde) number.
package cns

import "github.com/brazilian-utils/go/helpers"

const cnsSize = 15

const pattern = "000 0000 0000 0000"

var cnsRegex = helpers.DigitGroupsRegexp(3, 4, 4, 4)

// IsValid validates a CNS number: 15 digits. Definitive cards (starting
// 1 or 2) and provisional ones (starting 7, 8 or 9) each use their own
// modulus 11 rule; a number starting with 5 (or anything else) is
// rejected.
//
// The value is a string or a non-negative integer. Whitespace, '.', '-' and
// '/' are accepted between the groups of the mask, and whitespace around the
// value; anything else makes it invalid.
func IsValid(value interface{}) bool {
	raw, ok := helpers.LookupString(value)
	if !ok || !cnsRegex.MatchString(raw) {
		return false
	}

	digits := helpers.OnlyNumbers(raw)
	switch digits[0] {
	case '1', '2':
		return isValidDefinitive(digits)
	case '7', '8', '9':
		return isValidProvisional(digits)
	default:
		return false
	}
}

func isValidDefinitive(digits string) bool {
	pis := digits[:11]
	sum := 0
	for i := 0; i < 11; i++ {
		sum += int(pis[i]-'0') * (15 - i)
	}
	resto := sum % 11
	dv := 11 - resto

	var suffix string
	switch {
	case dv == 11:
		suffix = "0000"
	case dv == 10:
		sum2 := sum + 2
		resto2 := sum2 % 11
		dv2 := 11 - resto2
		suffix = "001" + string(rune('0'+dv2))
	default:
		suffix = "000" + string(rune('0'+dv))
	}

	return pis+suffix == digits
}

func isValidProvisional(digits string) bool {
	sum := 0
	for i := 0; i < 15; i++ {
		sum += int(digits[i]-'0') * (15 - i)
	}
	return sum%11 == 0
}

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to 15 digits first.
	Pad bool
}

// Format formats a CNS number into groups of 3-4-4-4 digits separated by
// spaces, masking as far as the digits go.
// The value is a string or a non-negative integer; anything else gives an
// empty string.
func Format(value interface{}, opts ...FormatOptions) string {
	return helpers.MaskDigits(value, pattern, len(opts) > 0 && opts[0].Pad)
}

// Parse removes CNS formatting and keeps only digits, capped to 15
// digits. The value is a string or a non-negative integer; anything else
// gives an empty string.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, cnsSize)
}
