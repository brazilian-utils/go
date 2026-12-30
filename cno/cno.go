// Package cno formats, parses and validates a CNO (Cadastro Nacional de
// Obras) number. The CNO replaced the CEI for construction works and
// kept its numbering (same rules as package cei).
package cno

import "github.com/brazilian-utils/go/helpers"

const cnoSize = 12

const pattern = "00.000.00000/00"

var cnoRegex = helpers.DigitGroupsRegexp(2, 3, 5, 2)

var weights = []int{7, 4, 1, 8, 5, 2, 1, 6, 3, 7, 4}

// IsValid validates a CNO: 12 digits, 11 base digits and one check
// digit. A value whose digits are all the same is rejected.
//
// The value is a string or a non-negative integer. Whitespace, '.', '-' and
// '/' are accepted between the groups of the mask, and whitespace around the
// value; anything else makes it invalid.
func IsValid(value interface{}) bool {
	raw, ok := helpers.LookupString(value)
	if !ok || !cnoRegex.MatchString(raw) {
		return false
	}
	digits := helpers.OnlyNumbers(raw)
	return !helpers.IsRepeated(digits) && checkDigit(digits[:11]) == int(digits[11]-'0')
}

func checkDigit(base string) int {
	sum := 0
	for i := 0; i < 11; i++ {
		sum += int(base[i]-'0') * weights[i]
	}
	reduced := sum/10 + sum%10
	unit := reduced % 10
	return (10 - unit) % 10
}

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to 12 digits first.
	Pad bool
}

// Format formats a CNO with the mask "00.000.00000/00" (the CEI
// numbering), masking as far as the digits go.
// The value is a string or a non-negative integer; anything else gives an
// empty string.
func Format(value interface{}, opts ...FormatOptions) string {
	return helpers.MaskDigits(value, pattern, len(opts) > 0 && opts[0].Pad)
}

// Parse removes CNO formatting and keeps only digits, capped to 12
// digits. The value is a string or a non-negative integer; anything else
// gives an empty string.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, cnoSize)
}
