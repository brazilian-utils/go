package boleto

import (
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

const (
	cobrancaPattern    = "00000.00000 00000.000000 00000.000000 0 00000000000000"
	arrecadacaoPattern = "00000000000-0 00000000000-0 00000000000-0 00000000000-0"
)

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to the length of the pattern
	// before masking.
	Pad bool
}

// Format formats a value as a boleto linha digitável.
//
// The 47-digit cobrança bancária linha digitável is grouped as
// "00000.00000 00000.000000 00000.000000 0 00000000000000". A 48-digit
// value starting with '8' (boleto de arrecadação) gets four blocks of 11
// digits, each followed by its check digit. Masks as far as the digits go;
// extra digits are dropped.
//
// value may be a string or a non-negative integer.
func Format(value interface{}, opts ...FormatOptions) string {
	raw, ok := helpers.LookupString(value)
	if !ok {
		return ""
	}
	digits := helpers.OnlyNumbers(raw)

	pattern := cobrancaPattern
	if len(digits) == arrecadacaoLineLength && strings.HasPrefix(digits, arrecadacaoProduct) {
		pattern = arrecadacaoPattern
	}
	return helpers.Mask(digits, pattern, len(opts) > 0 && opts[0].Pad)
}

// Parse removes boleto formatting and keeps only digits, capped to 47
// digits (48 for a boleto de arrecadação, detected by a leading '8').
//
// value may be a string or a non-negative integer.
func Parse(value interface{}) string {
	digits := helpers.ParseDigits(value, arrecadacaoLineLength)
	if len(digits) > lineLength && !strings.HasPrefix(digits, arrecadacaoProduct) {
		digits = digits[:lineLength]
	}
	return digits
}
