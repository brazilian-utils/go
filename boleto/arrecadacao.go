package boleto

import (
	"strconv"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

const arrecadacaoBlockLength = 11

type arrecadacao struct {
	segment int
	// hasEffectiveValue tells an amount in reais from a reference quantity.
	hasEffectiveValue bool
	amountCents       int64
}

// parseArrecadacao reads the digits of a boleto de arrecadação (FEBRABAN
// layout), as a linha digitável or as a barcode. Returns nil when they are not
// valid.
func parseArrecadacao(digits string) *arrecadacao {
	if !strings.HasPrefix(digits, arrecadacaoProduct) {
		return nil
	}
	barcode := digits
	if len(digits) == arrecadacaoLineLength {
		barcode = digits[0:11] + digits[12:23] + digits[24:35] + digits[36:47]
	}
	if len(barcode) != barcodeLength {
		return nil
	}

	checkDigit := arrecadacaoCheckDigit(barcode[2])
	if checkDigit == nil || checkDigit(barcode[:3]+barcode[4:]) != barcode[3] {
		return nil
	}
	if len(digits) == arrecadacaoLineLength {
		for start := 0; start < len(digits); start += arrecadacaoBlockLength + 1 {
			end := start + arrecadacaoBlockLength
			if checkDigit(digits[start:end]) != digits[end] {
				return nil
			}
		}
	}

	segment := int(barcode[1] - '0')
	if segment == 0 || segment == 8 {
		return nil
	}
	amount, _ := strconv.ParseInt(barcode[4:15], 10, 64)
	return &arrecadacao{
		segment:           segment,
		hasEffectiveValue: barcode[2] == '6' || barcode[2] == '8',
		amountCents:       amount,
	}
}

// arrecadacaoCheckDigit returns the check digit algorithm that the value
// identifier (third digit) asks for, or nil when there is no such identifier.
func arrecadacaoCheckDigit(identifier byte) func(string) byte {
	switch identifier {
	case '6', '7':
		return getMod10
	case '8', '9':
		return func(digits string) byte {
			return byte('0' + helpers.Mod11CheckDigit(digits))
		}
	}
	return nil
}
