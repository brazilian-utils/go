// Package cst validates a CST (Código de Situação Tributária) code
// against the ICMS (Tabela A + Tabela B), IPI and PIS/COFINS tables.
package cst

import (
	"regexp"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

var icmsCstCodes = map[string]bool{
	"00": true, "02": true, "10": true, "15": true, "20": true, "30": true,
	"40": true, "41": true, "50": true, "51": true, "53": true, "60": true,
	"61": true, "70": true, "90": true,
}

var ipiCstCodes = map[string]bool{
	"00": true, "01": true, "02": true, "03": true, "04": true, "05": true,
	"49": true, "50": true, "51": true, "52": true, "53": true, "54": true,
	"55": true, "99": true,
}

var pisCofinsCstCodes = map[string]bool{
	"01": true, "02": true, "03": true, "04": true, "05": true, "06": true,
	"07": true, "08": true, "09": true, "49": true, "50": true, "51": true,
	"52": true, "53": true, "54": true, "55": true, "56": true, "60": true,
	"61": true, "62": true, "63": true, "64": true, "65": true, "66": true,
	"67": true, "70": true, "71": true, "72": true, "73": true, "74": true,
	"75": true, "98": true, "99": true,
}

// codeRegex matches the 2 digits of Tabela B, or the origin digit of Tabela A
// followed by them.
var codeRegex = regexp.MustCompile(`^(?:\d{2}|\d` + helpers.Separators + `\d{2})$`)

// IsValidOptions controls IsValid.
type IsValidOptions struct {
	// Tax picks the table: "icms", "ipi", "pis" or "cofins". Omitted or
	// unknown, every table is accepted.
	Tax string
}

// IsValid checks whether value is valid for a tax's CST table. Accepts a
// string or a non-negative integer. An ICMS code has the 2 digits of Tabela B
// or 3 digits, the first one being the origin (0 to 8) of Tabela A, which may
// be followed by separators; an IPI or PIS/COFINS code has 2 digits. A single
// digit is padded to 3.
func IsValid(value interface{}, opts ...IsValidOptions) bool {
	raw, ok := helpers.LookupString(value)
	if !ok {
		return false
	}
	code := strings.TrimSpace(raw)
	if len(code) == 1 {
		code = "00" + code
	}
	if !codeRegex.MatchString(code) {
		return false
	}
	digits := helpers.OnlyNumbers(code)

	tax := ""
	if len(opts) > 0 {
		tax = opts[0].Tax
	}
	switch tax {
	case "icms":
		return isValidICMS(digits)
	case "ipi":
		return ipiCstCodes[digits]
	case "pis", "cofins":
		return pisCofinsCstCodes[digits]
	}
	return isValidICMS(digits) || ipiCstCodes[digits] || pisCofinsCstCodes[digits]
}

func isValidICMS(digits string) bool {
	if len(digits) == 3 {
		return digits[0] <= '8' && icmsCstCodes[digits[1:]]
	}
	return icmsCstCodes[digits]
}
