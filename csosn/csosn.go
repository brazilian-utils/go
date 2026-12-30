// Package csosn validates a CSOSN (Código de Situação da Operação no
// Simples Nacional) code against the official 10-code table (Ajuste
// SINIEF 07/2005 / NF-e MOC Tabela 5.3 Tabela B).
package csosn

import (
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

var validCodes = map[string]bool{
	"101": true, "102": true, "103": true,
	"201": true, "202": true, "203": true,
	"300": true, "400": true, "500": true, "900": true,
}

// IsValid checks whether value is one of the 10 official CSOSN codes.
// Accepts the bare 3 digits as a string, with or without whitespace around
// them, or a non-negative integer; a CSOSN has no printed grouping, so a
// masked value is rejected.
func IsValid(value interface{}) bool {
	raw, ok := helpers.LookupString(value)
	return ok && validCodes[strings.TrimSpace(raw)]
}
