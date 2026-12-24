package cnh

import (
	"fmt"
	"math/rand"

	"github.com/brazilian-utils/go/helpers"
)

const pattern = "000000000-00"

// Hides the first 3 digits and the 2 check digits.
const obfuscatedPattern = "***000000-**"

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to 11 digits first.
	Pad bool
	// Obfuscate hides the first 3 digits and the 2 check digits with '*',
	// after padding.
	Obfuscate bool
}

// Format formats a CNH number as "000000000-00" (9 digits, hyphen, 2
// check digits), masking as far as the digits go. The value is a string or
// a non-negative integer; anything else gives an empty string.
func Format(value interface{}, opts ...FormatOptions) string {
	var o FormatOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	masked := helpers.MaskDigits(value, pattern, o.Pad)
	if o.Obfuscate {
		return helpers.Obfuscate(masked, obfuscatedPattern)
	}
	return masked
}

// Parse removes CNH formatting and keeps only digits, capped to 11 digits.
// The value is a string or a non-negative integer; anything else gives an
// empty string.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, cnhSize)
}

// Generate generates a random valid CNH number (11 digits, unformatted).
func Generate() string {
	for {
		base := fmt.Sprintf("%09d", rand.Intn(1000000000))
		if !helpers.IsRepeated(base) {
			return base + checkDigits(base)
		}
	}
}
