package cnpj

import (
	"regexp"
	"strconv"

	"github.com/brazilian-utils/go/helpers"
)

// Every CNPJ has exactly 14 characters
const cnpjSize = 14

// Number of characters before the 2 check digits
const baseSize = 12

var numericRegex = helpers.DigitGroupsRegexp(2, 3, 3, 4, 2)

// alphanumericRegex accepts the same mask as numericRegex. The check digits
// are always numeric.
var alphanumericRegex = regexp.MustCompile(`^[` + helpers.Whitespace + `]*[0-9A-Za-z]{2}` + helpers.MaskSeparators +
	`[0-9A-Za-z]{3}` + helpers.MaskSeparators + `[0-9A-Za-z]{3}` + helpers.MaskSeparators +
	`[0-9A-Za-z]{4}` + helpers.MaskSeparators + `\d{2}[` + helpers.Whitespace + `]*$`)

// IsValidOptions controls IsValid.
type IsValidOptions struct {
	// Version selects the accepted format: 1 (default) numeric only,
	// 2 also accepts the alphanumeric CNPJ. Any other value is read as 1.
	Version int
}

// IsValid validates if a given CNPJ is valid. options[0].Version == 2
// also accepts the alphanumeric CNPJ (case-insensitive). Whitespace, '.',
// '-' and '/' are accepted between the groups of the mask, and whitespace
// around the value; any other character makes it invalid. A numeric CNPJ
// whose digits are all the same is reserved, so it is rejected.
func IsValid(cnpj string, options ...IsValidOptions) bool {
	regex := numericRegex
	if len(options) > 0 && options[0].Version == 2 {
		regex = alphanumericRegex
	}
	if !regex.MatchString(cnpj) {
		return false
	}
	cleaned := helpers.OnlyAlphanumeric(cnpj)
	return !helpers.IsRepeated(cleaned) && checkDigits(cleaned[:baseSize]) == cleaned[baseSize:]
}

// checkDigits computes the 2 check digits of the first 12 characters.
func checkDigits(base string) string {
	first := strconv.Itoa(helpers.Mod11CheckDigit(base))
	return first + strconv.Itoa(helpers.Mod11CheckDigit(base+first))
}
