package cpf

import (
	"strconv"

	"github.com/brazilian-utils/go/helpers"
)

// Every CPF has exactly 11 characters
const cpfSize = 11

// Number of digits before the 2 check digits
const baseSize = 9

var cpfRegex = helpers.DigitGroupsRegexp(3, 3, 3, 2)

// IsValid validates if a given CPF is valid. Whitespace, '.', '-' and '/'
// are accepted between the groups of the mask, and whitespace around the
// value; any other character makes it invalid. A CPF whose digits are all
// the same is reserved, so it is rejected.
func IsValid(cpf string) bool {
	if !cpfRegex.MatchString(cpf) {
		return false
	}
	digits := helpers.OnlyNumbers(cpf)
	return !helpers.IsRepeated(digits) && checkDigits(digits[:baseSize]) == digits[baseSize:]
}

// checkDigits computes the 2 check digits of the first 9 digits
func checkDigits(base string) string {
	first := strconv.Itoa(checkDigit(base))
	return first + strconv.Itoa(checkDigit(base+first))
}

// checkDigit computes a modulus 11 check digit, with weights from the number
// of digits plus 1 down to 2
func checkDigit(digits string) int {
	sum := 0
	for i := 0; i < len(digits); i++ {
		sum += int(digits[i]-'0') * (len(digits) + 1 - i)
	}
	if rest := sum % 11; rest >= 2 {
		return 11 - rest
	}
	return 0
}
