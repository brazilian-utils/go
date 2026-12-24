package voterid

import (
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

const pattern = "0000 0000 00 00"

// Hides the first 3 digits and the 2 check digits.
const obfuscatedPattern = "***0 0000 00 **"

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to 12 digits first.
	Pad bool
	// Obfuscate hides the first 3 digits and the 2 check digits with '*',
	// after padding.
	Obfuscate bool
}

// Format formats a voter ID as "0000 0000 00 00", masking as far as the
// digits go. It does not check if the number is valid. The value is a string
// or a non-negative integer; anything else gives an empty string.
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

// RemoveSymbols removes the voter ID formatting symbols (space, '.'),
// keeping everything else unchanged.
func RemoveSymbols(value string) string {
	r := strings.NewReplacer(" ", "", ".", "")
	return r.Replace(value)
}

// Parse removes voter ID formatting and keeps only digits, capped to 12
// digits. The value is a string or a non-negative integer; anything else
// gives an empty string.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, voterIDSize)
}
