package cpf

import (
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

const pattern = "000.000.000-00"

// Hides the first 3 digits and the 2 check digits.
const obfuscatedPattern = "***.000.000-**"

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to 11 digits first.
	Pad bool
	// Obfuscate hides the first 3 digits and the 2 check digits with '*',
	// after padding.
	Obfuscate bool
}

// Format formats a CPF as "000.000.000-00", masking as far as the digits
// go. The value is a string or a non-negative integer; anything else gives
// an empty string.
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

// RemoveSymbols removes the CPF formatting symbols ('.', '-'), keeping
// everything else unchanged.
func RemoveSymbols(value string) string {
	r := strings.NewReplacer(".", "", "-", "")
	return r.Replace(value)
}

// Parse removes CPF formatting and keeps only digits, capped to 11 digits.
// The value is a string or a non-negative integer; anything else gives an
// empty string.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, cpfSize)
}
