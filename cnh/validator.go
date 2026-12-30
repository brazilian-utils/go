package cnh

import (
	"fmt"

	"github.com/brazilian-utils/go/helpers"
)

// Every CNH has exactly 11 digits
const cnhSize = 11

// Number of digits before the 2 check digits
const baseSize = 9

// IsValid validates if a given CNH (Carteira Nacional de Habilitação) is valid.
// It checks the format (11 digits) and verifies both check digits. Whitespace,
// '.', '-' and '/' are ignored in any position; any other character makes the
// value invalid. A CNH whose digits are all the same is rejected.
func IsValid(cnh string) bool {
	digits := helpers.RemoveSeparators(cnh)
	if len(digits) != cnhSize || !helpers.IsDigits(digits) || helpers.IsRepeated(digits) {
		return false
	}
	return checkDigits(digits[:baseSize]) == digits[baseSize:]
}

// checkDigits computes the 2 check digits of the first 9 digits: the modulus
// 11 of the sums weighted by 9 to 1 and by 1 to 9, where 10 becomes 0. When the
// first one is 10, the second one is decremented by 2.
func checkDigits(base string) string {
	firstSum, secondSum := 0, 0
	for i := 0; i < baseSize; i++ {
		digit := int(base[i] - '0')
		firstSum += digit * (9 - i)
		secondSum += digit * (i + 1)
	}

	first, second := firstSum%11, secondSum%11
	if first == 10 {
		first = 0
		second = (second + 9) % 11
	}
	if second == 10 {
		second = 0
	}
	return fmt.Sprintf("%d%d", first, second)
}
