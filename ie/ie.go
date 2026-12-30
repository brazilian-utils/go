// Package ie validates a Brazilian state tax registration number
// (inscrição estadual), with the length, prefix and check digit rule that
// each state publishes (see http://www.sintegra.gov.br/insc_est.html).
package ie

import (
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

// validators has the rule of each state. SP receives the letters and digits
// of the registration, the others only its digits.
var validators = map[string]func(ie string) bool{
	"AC": isValidAC, "AL": isValidAL, "AM": isValidMod11, "AP": isValidAP,
	"BA": isValidBA, "CE": isValidMod11, "DF": isValidDF, "ES": isValidMod11,
	"GO": isValidGO, "MA": isValidMA, "MG": isValidMG, "MS": isValidMS,
	"MT": isValidMT, "PA": isValidPA, "PB": isValidMod11, "PE": isValidPE,
	"PI": isValidMod11, "PR": isValidPR, "RJ": isValidRJ, "RN": isValidRN,
	"RO": isValidRO, "RR": isValidRR, "RS": isValidRS, "SC": isValidMod11,
	"SE": isValidMod11, "SP": isValidSP, "TO": isValidTO,
}

// IsValidParams carries the registration and the state.
type IsValidParams struct {
	// Value is the inscrição estadual to check. Only its digits are read
	// (letters too for SP); any other character is ignored.
	Value string
	// State is the 2-letter state code (case-insensitive).
	State string
}

// IsValid checks whether value is a valid inscrição estadual of the given
// state: length, prefix (when the state fixes one) and check digits. An
// unknown state is invalid.
func IsValid(params IsValidParams) bool {
	uf := strings.ToUpper(helpers.TrimSpace(params.State))
	validator, ok := validators[uf]
	if !ok {
		return false
	}
	if uf == "SP" {
		return validator(helpers.OnlyAlphanumeric(params.Value))
	}
	return validator(helpers.OnlyNumbers(params.Value))
}
