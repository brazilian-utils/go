package renavam

import (
	"regexp"

	"github.com/brazilian-utils/go/helpers"
)

const renavamSize = 11

// renavamRegex accepts the old format (9 digits) and the new one (11).
var renavamRegex = regexp.MustCompile(`^(?:\d{9}|\d{11})$`)

var weights = []int{2, 3, 4, 5, 6, 7, 8, 9, 2, 3}

// IsValid validates a Brazilian vehicle registration number (RENAVAM): 11
// digits, or the 9 digits of the old format, left-padded with zeros to 11. A
// RENAVAM whose digits are all the same is rejected.
//
// The value is a string or a non-negative integer. Whitespace, '.', '-' and
// '/' are ignored in any position; anything else makes it invalid.
func IsValid(renavam interface{}) bool {
	raw, ok := helpers.LookupString(renavam)
	if !ok {
		return false
	}
	digits := helpers.RemoveSeparators(raw)
	if !renavamRegex.MatchString(digits) {
		return false
	}
	digits = helpers.PadLeft(digits, renavamSize)
	return !helpers.IsRepeated(digits) && checkDigit(digits) == int(digits[10]-'0')
}

// checkDigit computes the verification digit from the first 10 digits (reversed).
func checkDigit(renavam string) int {
	sum := 0
	for i := 0; i < 10; i++ {
		// Reverse: digit at position 9-i gets weight at position i
		sum += int(renavam[9-i]-'0') * weights[i]
	}
	dv := 11 - (sum % 11)
	if dv >= 10 {
		return 0
	}
	return dv
}
