package boleto

import (
	"regexp"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

const (
	// lineLength is the size of a cobrança bancária linha digitável.
	lineLength = 47
	// arrecadacaoLineLength is the size of an arrecadação linha digitável.
	arrecadacaoLineLength = 48
	// barcodeLength is the size of the barcode of both kinds of boleto.
	barcodeLength = 44

	// arrecadacaoProduct is the first digit of every boleto de arrecadação.
	arrecadacaoProduct = "8"

	// realCurrencyCode is the currency digit of a boleto in reais.
	realCurrencyCode = '9'

	// ispbOnlyPrefix starts a boleto of an institution without a COMPE code:
	// bank 988 and currency 0. The ISPB is in the amount field.
	ispbOnlyPrefix = "9880"
)

// formatRegex matches digits with any run of separators between them.
var formatRegex = regexp.MustCompile(`^\d(?:` + helpers.Separators + `\d)*$`)

// IsValid validates a boleto: the 47-digit linha digitável or the 44-digit
// barcode of a cobrança bancária, or the 48-digit linha digitável or the
// 44-digit barcode of a boleto de arrecadação.
//
// Whitespace, '.', '-' and '/' are accepted between the digits; any other
// character makes the value invalid.
func IsValid(digitableLine string) bool {
	digits, ok := readDigits(digitableLine)
	if !ok {
		return false
	}
	return parseArrecadacao(digits) != nil || cobrancaBarcode(digits) != ""
}

// readDigits returns the digits of a value that has only digits and separators
// between them.
func readDigits(value string) (string, bool) {
	value = helpers.TrimSpace(value)
	return helpers.OnlyNumbers(value), formatRegex.MatchString(value)
}

// cobrancaBarcode returns the barcode of a cobrança bancária given as a linha
// digitável or as a barcode, or "" when it is not valid.
func cobrancaBarcode(digits string) string {
	barcode := digits
	switch len(digits) {
	case barcodeLength:
		if strings.HasPrefix(digits, arrecadacaoProduct) {
			return ""
		}
	case lineLength:
		if getMod10(digits[0:9]) != digits[9] ||
			getMod10(digits[10:20]) != digits[20] ||
			getMod10(digits[21:31]) != digits[31] {
			return ""
		}
		barcode = digits[0:4] + digits[32:47] + digits[4:9] + digits[10:20] + digits[21:31]
	default:
		return ""
	}

	ispbOnly := strings.HasPrefix(barcode, ispbOnlyPrefix) && barcode[5:11] == "000000"
	if barcode[3] != realCurrencyCode && !ispbOnly {
		return ""
	}
	if getMod11(barcode[:4]+barcode[5:]) != barcode[4] {
		return ""
	}
	return barcode
}

// getMod10 computes a modulus 10 check digit (weights 2 and 1 from the right).
func getMod10(digits string) byte {
	sum := 0
	for i := 0; i < len(digits); i++ {
		value := int(digits[len(digits)-1-i] - '0')
		if i%2 == 0 {
			value *= 2
		}
		if value > 9 {
			value -= 9
		}
		sum += value
	}
	return byte('0' + (10-sum%10)%10)
}

// getMod11 computes the general check digit of a cobrança bancária, which is
// never 0.
func getMod11(digits string) byte {
	digit := helpers.Mod11CheckDigit(digits)
	if digit == 0 {
		digit = 1
	}
	return byte('0' + digit)
}
