// Package creditcard validates a generic payment card number (Luhn).
package creditcard

import (
	"regexp"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

// formatRegex matches digits with any run of separators between them.
var formatRegex = regexp.MustCompile(`^\d(?:` + helpers.Separators + `\d)*$`)

// IsValid validates a payment card number (credit or debit): 12 to 19
// digits and a Luhn check digit. No brand detection, issuer range
// lookup, expiry or CVV check. A number whose digits are all the same is
// rejected even though it passes Luhn.
//
// value may be a string or a non-negative integer. A string may contain
// whitespace, '.', '-' and '/' between the digits; any other character, or a
// '.', '-' or '/' before or after them, makes it invalid.
func IsValid(value interface{}) bool {
	raw, ok := helpers.LookupString(value)
	if !ok || !formatRegex.MatchString(helpers.TrimSpace(raw)) {
		return false
	}
	digits := helpers.OnlyNumbers(raw)
	if len(digits) < 12 || len(digits) > 19 {
		return false
	}
	return !allSameDigit(digits) && luhnValid(digits)
}

func allSameDigit(s string) bool {
	return strings.Count(s, s[:1]) == len(s)
}

func luhnValid(digits string) bool {
	sum := 0
	double := false
	for i := len(digits) - 1; i >= 0; i-- {
		d := int(digits[i] - '0')
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return sum%10 == 0
}
