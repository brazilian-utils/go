// Package certidao formats, parses and validates the matrícula of a
// certidão de registro civil (art. 473 of the Código Nacional de Normas
// da Corregedoria Nacional de Justiça).
package certidao

import (
	"strconv"

	"github.com/brazilian-utils/go/helpers"
)

const certidaoSize = 32

// Number of digits before the 2 check digits
const baseSize = 30

const serviceCode = "55"

const pattern = "000000 00 00 0000 0 00000 000 0000000 00"

var certidaoRegex = helpers.DigitGroupsRegexp(6, 2, 2, 4, 1, 5, 3, 7, 2)

// bookTypes has the names of the book types, in the order of their raw codes
// (1-9).
var bookTypes = []string{
	"birth",
	"marriage",
	"religious-marriage",
	"death",
	"stillbirth",
	"banns",
	"other",
	"emancipation",
	"interdiction",
}

// checkDigit computes a modulus 11 check digit, where 10 becomes 1. The
// weights increase by 1 from left to right, up to 31 for the last digit.
func checkDigit(digits string) int {
	sum := 0
	for i := 0; i < len(digits); i++ {
		sum += int(digits[i]-'0') * (certidaoSize - len(digits) + i)
	}
	if rest := sum % 11; rest < 10 {
		return rest
	}
	return 1
}

// checkDigits computes the 2 check digits of the first 30 digits.
func checkDigits(base string) string {
	first := strconv.Itoa(checkDigit(base))
	return first + strconv.Itoa(checkDigit(base+first))
}

// IsValidOptions controls IsValid.
type IsValidOptions struct {
	// Accept narrows the valid book types to the listed ones: "birth",
	// "marriage", "religious-marriage", "death", "stillbirth", "banns",
	// "other", "emancipation" and "interdiction". Default (nil): every
	// type. An empty list accepts none.
	Accept []string
}

// IsValid validates the 32-digit matrícula of a certidão de registro
// civil. Whitespace, '.', '-' and '/' are accepted between the groups of the
// mask, and whitespace around the value; any other character makes it
// invalid.
func IsValid(value string, opts ...IsValidOptions) bool {
	if !certidaoRegex.MatchString(value) {
		return false
	}
	digits := helpers.OnlyNumbers(value)
	if digits[8:10] != serviceCode || checkDigits(digits[:baseSize]) != digits[baseSize:] {
		return false
	}

	typeCode := int(digits[14] - '0')
	if typeCode == 0 {
		return false
	}
	if len(opts) == 0 || opts[0].Accept == nil {
		return true
	}
	return helpers.Contains(opts[0].Accept, bookTypes[typeCode-1])
}

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to 32 digits first.
	Pad bool
}

// Format formats the matrícula into the printed mask of art. 473: the 32
// digits grouped as 6 2 2 4 1 5 3 7 2, separated by spaces. Masks as far
// as the digits go.
// The value is a string or a non-negative integer; anything else gives an
// empty string.
func Format(value interface{}, opts ...FormatOptions) string {
	return helpers.MaskDigits(value, pattern, len(opts) > 0 && opts[0].Pad)
}

// Parse removes the certidão matrícula formatting and keeps only digits,
// capped to 32 digits. The value is a string or a non-negative integer;
// anything else gives an empty string.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, certidaoSize)
}

// Info is the parsed matrícula of a certidão de registro civil.
type Info struct {
	RegistryCNS string
	Acervo      string
	Service     string
	Year        int
	// Type is the name of the book type, one of those of
	// IsValidOptions.Accept.
	Type        string
	TypeCode    int
	Book        string
	Page        string
	Term        string
	CheckDigits string
}

// GetInfo parses the matrícula into its fields; returns nil when it is
// not valid (same rules as IsValid).
func GetInfo(value string) *Info {
	if !IsValid(value) {
		return nil
	}
	digits := helpers.OnlyNumbers(value)

	year, _ := strconv.Atoi(digits[10:14])
	typeCode := int(digits[14] - '0')

	return &Info{
		RegistryCNS: digits[0:6],
		Acervo:      digits[6:8],
		Service:     digits[8:10],
		Year:        year,
		Type:        bookTypes[typeCode-1],
		TypeCode:    typeCode,
		Book:        digits[15:20],
		Page:        digits[20:23],
		Term:        digits[23:baseSize],
		CheckDigits: digits[baseSize:],
	}
}
