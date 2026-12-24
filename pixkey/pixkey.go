// Package pixkey identifies a Pix key (chave Pix) and normalizes it to
// the canonical form the DICT expects inside a BR Code.
package pixkey

import (
	"regexp"
	"strings"

	"github.com/brazilian-utils/go/areacode"
	"github.com/brazilian-utils/go/cnpj"
	"github.com/brazilian-utils/go/cpf"
	"github.com/brazilian-utils/go/helpers"
)

// The patterns of the DICT, except for the masks accepted in a CPF, a CNPJ and
// a phone number.
var (
	evpRegex   = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	emailRegex = regexp.MustCompile("^[a-z0-9.!#$'*+/=?^_`{|}~-]+@" +
		`[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)*$`)
	cpfRegex  = regexp.MustCompile(`^\d{3}` + sep + `\d{3}` + sep + `\d{3}` + sep + `\d{2}$`)
	cnpjRegex = regexp.MustCompile(`^[0-9A-Za-z]{2}` + sep + `[0-9A-Za-z]{3}` + sep + `[0-9A-Za-z]{3}` + sep + `[0-9A-Za-z]{4}` + sep + `\d{2}$`)

	phoneRegex       = regexp.MustCompile(`^[\d ()+.-]+$`)
	countryCodeRegex = regexp.MustCompile(`^(?:\+|00) *55`)
	// nationalMobileRegex matches a DDD plus the 9 digits of a mobile number.
	nationalMobileRegex = regexp.MustCompile(`^\d{2}[789]\d{8}$`)
)

const (
	sep            = helpers.Separators
	maxEmailLength = 77
)

// Info is the identified Pix key.
type Info struct {
	// Type is one of "cpf", "cnpj", "email", "phone" or "evp".
	Type string
	// Value is the canonical form of the key.
	Value string
}

// GetInfo identifies a Pix key and normalizes it to the canonical form;
// returns nil when the value is not a valid Pix key. A CPF, a CNPJ (numeric or
// alphanumeric) and a phone number may have their usual mask, and the country
// code of the phone number is optional. 11 digits that are both a CPF and a
// phone number are a CPF.
func GetInfo(value string) *Info {
	trimmed := strings.TrimSpace(value)
	lower := strings.ToLower(trimmed)

	if evpRegex.MatchString(lower) {
		return &Info{Type: "evp", Value: lower}
	}
	if strings.Contains(trimmed, "@") {
		if emailRegex.MatchString(lower) && len(lower) <= maxEmailLength {
			return &Info{Type: "email", Value: lower}
		}
		return nil
	}
	if key := helpers.OnlyAlphanumeric(trimmed); cnpjRegex.MatchString(trimmed) && isCNPJ(key) {
		return &Info{Type: "cnpj", Value: key}
	}
	if key := helpers.OnlyNumbers(trimmed); cpfRegex.MatchString(trimmed) && cpf.IsValid(key) {
		return &Info{Type: "cpf", Value: key}
	}
	if phoneRegex.MatchString(trimmed) {
		if national := nationalNumber(trimmed); isMobile(national) {
			return &Info{Type: "phone", Value: "+55" + national}
		}
	}
	return nil
}

func isCNPJ(key string) bool {
	if helpers.IsDigits(key) {
		return cnpj.IsValid(key)
	}
	return cnpj.IsValid(key, cnpj.IsValidOptions{Version: 2})
}

// nationalNumber returns the digits of a phone number without the country code.
// "+55" and "0055" are always the country code; a bare "55" only when a whole
// mobile number follows it, since 55 is also a DDD.
func nationalNumber(value string) string {
	if prefix := countryCodeRegex.FindString(value); prefix != "" {
		return helpers.OnlyNumbers(value[len(prefix):])
	}
	digits := helpers.OnlyNumbers(value)
	for _, prefix := range []string{"0055", "55"} {
		if national, found := strings.CutPrefix(digits, prefix); found && len(national) == 11 {
			return national
		}
	}
	return digits
}

func isMobile(national string) bool {
	return nationalMobileRegex.MatchString(national) && areacode.GetInfo(national[:2]) != nil
}

// IsValidOptions controls IsValid.
type IsValidOptions struct {
	// Types restricts the accepted key types to this list ("cpf",
	// "cnpj", "email", "phone", "evp"). An empty (non-nil) slice rejects
	// everything. Default: every type.
	Types []string
}

// IsValid checks whether value is a valid Pix key: a CPF, a CNPJ, an
// email, a Brazilian mobile phone or a random EVP key.
func IsValid(value string, opts ...IsValidOptions) bool {
	info := GetInfo(value)
	if info == nil {
		return false
	}
	if len(opts) > 0 && opts[0].Types != nil {
		return helpers.Contains(opts[0].Types, info.Type)
	}
	return true
}
