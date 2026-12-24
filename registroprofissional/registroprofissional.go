// Package registroprofissional checks the structure of a professional
// council registration number (registro/inscrição profissional): digit
// count and UF only, never a check digit (there is no published one for
// OAB, CRM, CRO or CRP, and CREA is not covered).
package registroprofissional

import (
	"regexp"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

var brazilianUFs = map[string]bool{
	"AC": true, "AL": true, "AP": true, "AM": true, "BA": true, "CE": true,
	"DF": true, "ES": true, "GO": true, "MA": true, "MT": true, "MS": true,
	"MG": true, "PA": true, "PB": true, "PR": true, "PE": true, "PI": true,
	"RJ": true, "RN": true, "RS": true, "RO": true, "RR": true, "SC": true,
	"SP": true, "SE": true, "TO": true,
}

// registrationRegex accepts the letters, the digits and the mask characters,
// which are ignored in any position.
var registrationRegex = regexp.MustCompile(`^[0-9A-Za-z` + helpers.Whitespace + `.\-/]+$`)

// The regular expressions below read the value with only its letters
// (upper-cased) and digits.

// oabCrmRegex: 4 to 6 digits plus the UF ("123456/SP" or "123456-SP").
var oabCrmRegex = regexp.MustCompile(`^\d{4,6}([A-Z]{2})$`)

// croRegex: 3 to 6 digits plus the UF ("12345/SP").
var croRegex = regexp.MustCompile(`^\d{3,6}([A-Z]{2})$`)

// croFullRegex: the form of art. 115, § 1º, of the Consolidação das Normas do
// CFO: "CRO" and the UF, optionally a category, 3 to 6 digits and optionally
// a suffix ("CRO-SP-TPD 1234-IS").
var croFullRegex = regexp.MustCompile(`^CRO([A-Z]{2})([A-Z]{1,3})?\d{3,6}(IS|R)?$`)

// croSuffixes has the suffixes accepted by each CRO category: IS (inscrição
// secundária) and R (inscrição remida). No category is a cirurgião-dentista.
var croSuffixes = map[string][]string{
	"":    {"IS", "R"},
	"TPD": {"IS", "R"},
	"TSB": {"IS"},
	"ASB": {"IS"},
	"APD": {"IS"},
	"CLM": {},
	"CLF": {},
	"LPM": {},
	"LPF": {},
	"PV":  {},
	"T":   {},
}

// crpRegex: a 2-digit regional code (01-24) plus 4 to 6 digits.
var crpRegex = regexp.MustCompile(`^(\d{2})\d{4,6}$`)

// crcRegex: UF, 6 digits, registration type (O or P) and a digit,
// optionally a transfer suffix ("SP-123456/O-3 T-MG").
var crcRegex = regexp.MustCompile(`^([A-Z]{2})\d{6}[OP]\d(?:[TS]([A-Z]{2}))?$`)

// IsValidParams carries the registration to check.
type IsValidParams struct {
	// Value is the registration number to check. Whitespace, '.', '-' and
	// '/' are ignored; any other symbol makes it invalid.
	Value string
	// Council is one of "OAB", "CRM", "CRO", "CRP" or "CRC".
	Council string
	// State, when given, is matched against the registration's UF
	// (case-insensitive). For CRP this is ignored (a CRP regional code is
	// not a state code).
	State string
}

// IsValid checks the structure of a professional council registration
// number: digit count and UF only, never a check digit.
func IsValid(params IsValidParams) bool {
	if !registrationRegex.MatchString(params.Value) {
		return false
	}
	value := helpers.OnlyAlphanumeric(params.Value)

	if params.Council == "CRP" {
		m := crpRegex.FindStringSubmatch(value)
		return m != nil && m[1] >= "01" && m[1] <= "24"
	}

	uf := ""
	switch params.Council {
	case "OAB", "CRM":
		if m := oabCrmRegex.FindStringSubmatch(value); m != nil {
			uf = m[1]
		}
	case "CRO":
		uf = croUF(value)
	case "CRC":
		if m := crcRegex.FindStringSubmatch(value); m != nil && (m[2] == "" || brazilianUFs[m[2]]) {
			uf = m[1]
		}
	}
	if !brazilianUFs[uf] {
		return false
	}
	return params.State == "" || uf == strings.ToUpper(strings.TrimSpace(params.State))
}

// croUF returns the UF of a CRO registration, or an empty string when it does
// not follow any of the 2 forms.
func croUF(value string) string {
	if m := croRegex.FindStringSubmatch(value); m != nil {
		return m[1]
	}
	m := croFullRegex.FindStringSubmatch(value)
	if m == nil {
		return ""
	}
	suffixes, known := croSuffixes[m[2]]
	if !known || (m[3] != "" && !helpers.Contains(suffixes, m[3])) {
		return ""
	}
	return m[1]
}
