package pis

import (
	"fmt"
	"math/rand"
	"regexp"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

const pisSize = 11

const pattern = "000.00000.00-0"

// Hides the first 3 digits and the check digit.
const obfuscatedPattern = "***.00000.00-*"

// pisRegex accepts the digits and the ignored characters, in any position.
var pisRegex = regexp.MustCompile(`^[0-9` + helpers.Whitespace + `().,*/\-]*$`)

var weights = []int{3, 2, 9, 8, 7, 6, 5, 4, 3, 2}

// IsValid checks if a PIS (Programa de Integração Social) number is valid:
// 10 base digits and a modulus 11 check digit. Whitespace and the characters
// '.', '-', '/', '(', ')', ',' and '*' are ignored in any position; any other
// character makes the value invalid. A number whose digits are all the same
// is rejected even if the check digit happens to match (same rule as
// CPF/CNPJ).
func IsValid(pis string) bool {
	if !pisRegex.MatchString(pis) {
		return false
	}
	digits := helpers.OnlyNumbers(pis)
	if len(digits) != pisSize || helpers.IsRepeated(digits) {
		return false
	}
	return int(digits[10]-'0') == checksum(digits[:10])
}

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to 11 digits first.
	Pad bool
	// Obfuscate hides the first 3 digits and the check digit with '*',
	// after padding.
	Obfuscate bool
}

// Format formats a PIS as "000.00000.00-0", masking as far as the digits
// go. It does not check if the number is valid. The value is a string or a
// non-negative integer; anything else gives an empty string.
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

// Generate generates a random valid PIS number.
func Generate() string {
	for {
		base := fmt.Sprintf("%010d", rand.Int63n(10000000000))
		if !helpers.IsRepeated(base) {
			return base + fmt.Sprintf("%d", checksum(base))
		}
	}
}

// RemoveSymbols removes the PIS formatting symbols ('.', '-'), keeping
// everything else unchanged.
func RemoveSymbols(value string) string {
	r := strings.NewReplacer(".", "", "-", "")
	return r.Replace(value)
}

// Parse removes PIS formatting and keeps only digits, capped to 11
// digits. The value is a string or a non-negative integer; anything else
// gives an empty string.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, pisSize)
}

// checksum computes the check digit for the first 10 digits of a PIS.
func checksum(base string) int {
	sum := 0
	for i, w := range weights {
		sum += int(base[i]-'0') * w
	}
	digit := 11 - (sum % 11)
	if digit >= 10 {
		return 0
	}
	return digit
}
