// Package caepf formats, parses and validates a CAEPF (Cadastro de
// Atividade Econômica da Pessoa Física) number.
package caepf

import (
	"strconv"

	"github.com/brazilian-utils/go/helpers"
)

const caepfSize = 14

// Number of digits before the 2 check digits
const baseSize = 12

const pattern = "000.000.000/000-00"

var caepfRegex = helpers.DigitGroupsRegexp(3, 3, 3, 3, 2)

// IsValid validates a CAEPF: 14 digits, the 9-digit CPF base of the
// holder, a 3-digit sequence and 2 check digits (CNPJ modulus 11,
// shifted by 12 mod 100). A base (first 12 digits) whose digits are all
// the same is rejected.
//
// The value is a string or a non-negative integer. Whitespace, '.', '-' and
// '/' are accepted between the groups of the mask, and whitespace around the
// value; anything else makes it invalid.
func IsValid(value interface{}) bool {
	raw, ok := helpers.LookupString(value)
	if !ok || !caepfRegex.MatchString(raw) {
		return false
	}

	digits := helpers.OnlyNumbers(raw)
	base := digits[:baseSize]
	if helpers.IsRepeated(base) {
		return false
	}

	first := helpers.Mod11CheckDigit(base)
	second := helpers.Mod11CheckDigit(base + strconv.Itoa(first))
	actual, _ := strconv.Atoi(digits[baseSize:])
	return actual == (first*10+second+12)%100
}

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to 14 digits first.
	Pad bool
}

// Format formats a CAEPF with the mask "000.000.000/000-00", masking as
// far as the digits go.
// The value is a string or a non-negative integer; anything else gives an
// empty string.
func Format(value interface{}, opts ...FormatOptions) string {
	return helpers.MaskDigits(value, pattern, len(opts) > 0 && opts[0].Pad)
}

// Parse removes CAEPF formatting and keeps only digits, capped to 14
// digits. The value is a string or a non-negative integer; anything else
// gives an empty string.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, caepfSize)
}
