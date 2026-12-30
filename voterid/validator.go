package voterid

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/brazilian-utils/go/helpers"
)

const voterIDSize = 12

// voterIDRegex accepts the sequential number (up to 8 digits, its leading
// zeros may be left out), the federative union and the check digits, with
// any of the usual separators between the groups of the mask.
var voterIDRegex = regexp.MustCompile(`^` + helpers.MaskSeparators + `(?:(?:\d{1,4}` + helpers.MaskSeparators + `)?\d{4}|\d{1,3})` +
	helpers.MaskSeparators + `\d{2}` + helpers.MaskSeparators + `\d{2}` + helpers.MaskSeparators + `$`)

// Valid federative union codes (01-28)
var validFederativeUnions = []string{
	"01", "02", "03", "04", "05", "06", "07", "08", "09", "10",
	"11", "12", "13", "14", "15", "16", "17", "18", "19", "20",
	"21", "22", "23", "24", "25", "26", "27", "28",
}

// São Paulo and Minas Gerais codes
var spMgCodes = []string{"01", "02"}

// IsValid validates if a given voter ID is valid
// It checks format, length, federative union codes, and verifying digits.
// The leading zeros of the sequential number may be left out. Whitespace, '.',
// '-' and '/' are accepted around and between the groups of the mask; any
// other character makes the value invalid
func IsValid(voterID string) bool {
	_, ok := parseValid(voterID)
	return ok
}

// parseValid returns the 12 digits of a voter ID, and false when it is not
// valid
func parseValid(voterID string) (string, bool) {
	if !voterIDRegex.MatchString(voterID) {
		return "", false
	}
	digits := helpers.PadLeft(helpers.OnlyNumbers(voterID), voterIDSize)
	federativeUnion := digits[8:10]
	if !isFederativeUnionValid(federativeUnion) {
		return "", false
	}
	return digits, checkDigits(digits[:8], federativeUnion) == digits[10:]
}

// isFederativeUnionValid checks if the federative union code is valid (01-28)
func isFederativeUnionValid(federativeUnion string) bool {
	return helpers.Contains(validFederativeUnions, federativeUnion)
}

// checkDigits calculates the 2 verifying digits
func checkDigits(sequentialNumber string, federativeUnion string) string {
	vd1 := calculateVD1(sequentialNumber, federativeUnion)
	return fmt.Sprintf("%d%d", vd1, calculateVD2(federativeUnion, vd1))
}

// calculateVD1 calculates the first verifying digit
func calculateVD1(sequentialNumber string, federativeUnion string) int {
	// Weights: 2, 3, 4, 5, 6, 7, 8, 9
	sum := 0
	for i := 0; i < 8; i++ {
		digit, _ := strconv.Atoi(string(sequentialNumber[i]))
		sum += digit * (i + 2)
	}

	rest := sum % 11
	vd1 := rest

	// Edge case: rest == 0 and federative union is SP or MG
	if rest == 0 && helpers.Contains(spMgCodes, federativeUnion) {
		vd1 = 1
	}

	// Edge case: rest == 10
	if rest == 10 {
		vd1 = 0
	}

	return vd1
}

// calculateVD2 calculates the second verifying digit
func calculateVD2(federativeUnion string, vd1 int) int {
	// Weights: 7, 8, 9
	digit0, _ := strconv.Atoi(string(federativeUnion[0]))
	digit1, _ := strconv.Atoi(string(federativeUnion[1]))

	sum := (digit0 * 7) + (digit1 * 8) + (vd1 * 9)

	rest := sum % 11
	vd2 := rest

	// Edge case: rest == 0 and federative union is SP or MG
	if rest == 0 && helpers.Contains(spMgCodes, federativeUnion) {
		vd2 = 1
	}

	// Edge case: rest == 10
	if rest == 10 {
		vd2 = 0
	}

	return vd2
}
