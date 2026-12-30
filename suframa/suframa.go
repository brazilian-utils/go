// Package suframa formats, parses, validates and generates a SUFRAMA
// registration number (inscrição SUFRAMA).
package suframa

import (
	"fmt"
	"math/rand"
	"regexp"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

const suframaSize = 9

const pattern = "00.0000.000"

var suframaRegex = regexp.MustCompile(`^\d{1,2}` + helpers.Separators + `\d{4}` + helpers.Separators + `\d{2}` + helpers.Separators + `\d$`)

// IsValid validates a SUFRAMA registration number: 9 digits (sector,
// sequence, locality and a modulus 11 check digit), with or without the
// mask. The leading zero may be left out; the sector "00" does not exist.
func IsValid(suframa string) bool {
	trimmed := helpers.TrimSpace(suframa)
	if !suframaRegex.MatchString(trimmed) {
		return false
	}
	digits := helpers.PadLeft(helpers.OnlyNumbers(trimmed), suframaSize)
	if strings.HasPrefix(digits, "00") {
		return false
	}
	base := digits[:suframaSize-1]
	return int(digits[suframaSize-1]-'0') == helpers.Mod11CheckDigit(base)
}

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to 9 digits first.
	Pad bool
}

// Format formats a SUFRAMA registration number with the mask
// "NN.NNNN.NNN". Does not validate. Masks as far as the digits go.
func Format(value interface{}, opts ...FormatOptions) string {
	return helpers.MaskDigits(value, pattern, len(opts) > 0 && opts[0].Pad)
}

// Parse removes SUFRAMA formatting and keeps only digits, capped to 9
// digits. Nothing is left-padded.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, suframaSize)
}

// Generate generates a random valid SUFRAMA registration number (9 digits,
// unformatted).
func Generate() string {
	// From 01000000, so that the sector is never "00".
	base := fmt.Sprintf("%08d", 1000000+rand.Intn(99000000))
	return fmt.Sprintf("%s%d", base, helpers.Mod11CheckDigit(base))
}
