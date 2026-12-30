// Package nfekey formats, parses and validates a DF-e (Documento Fiscal
// eletrônico) access key (chave de acesso): NF-e, NFC-e, CT-e, MDF-e,
// CT-e OS, GTV-e, BP-e, NF3e and NFCom.
package nfekey

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/brazilian-utils/go/helpers"
	"github.com/brazilian-utils/go/state"
)

const keySize = 44

const pattern = "0000 0000 0000 0000 0000 0000 0000 0000 0000 0000 0000"

// The characters alphanumericStart to alphanumericEnd (exclusive) of the key,
// the root and the order of the issuer's CNPJ, may be letters.
const (
	alphanumericStart = 6
	alphanumericEnd   = 18
)

// emissionTypes are the emission types (tpEmis) of each model: NF-e (55),
// NFC-e (65), CT-e (57), MDF-e (58), CT-e OS (67), GTV-e (64), BP-e (63),
// NF3e (66) and NFCom (62). CF-e-SAT (59) is out.
var emissionTypes = map[string]string{
	"55": "12345679",
	"57": "134578",
	"58": "123",
	"62": "12",
	"63": "12",
	"64": "1278",
	"65": "12345679",
	"66": "12",
	"67": "1578",
}

var (
	// idPrefixRegex matches the XML Id prefixes stripped before parsing.
	idPrefixRegex = regexp.MustCompile(`(?i)^(?:nfe|cte|mdfe|bpe|nf3e|nfcom)`)
	// maskRegex accepts separators only between groups of 4 characters.
	maskRegex = regexp.MustCompile(`^[0-9A-Za-z]{4}(?:` + helpers.Separators + `[0-9A-Za-z]{4})*$`)
	keyRegex  = regexp.MustCompile(`^[0-9]{6}[0-9A-Z]{12}[0-9]{26}$`)
)

func stripPrefix(value string) string {
	return idPrefixRegex.ReplaceAllString(helpers.TrimSpace(value), "")
}

// sanitize keeps the digits of a key and, only where the CNPJ may have them,
// the letters, upper-cased.
func sanitize(value string) string {
	var key []byte
	for _, c := range []byte(helpers.OnlyAlphanumeric(value)) {
		if c <= '9' || len(key) >= alphanumericStart && len(key) < alphanumericEnd {
			key = append(key, c)
		}
	}
	return string(key)
}

// Parse removes the formatting of a DF-e access key, given as a string or as a
// non-negative integer, capped to 44 characters. The XML Id prefixes are
// stripped first. Only digits are kept, except in the CNPJ (characters 7 to
// 18), which may have letters.
func Parse(value interface{}) string {
	raw, ok := helpers.LookupString(value)
	if !ok {
		return ""
	}
	key := sanitize(stripPrefix(raw))
	if len(key) > keySize {
		key = key[:keySize]
	}
	return key
}

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to 44 characters first.
	Pad bool
}

// Format formats a DF-e access key into groups of 4 characters separated by
// spaces, as the DANFE and the other auxiliary documents print it. Does
// not validate. Masks as far as the value goes.
func Format(value interface{}, opts ...FormatOptions) string {
	return helpers.Mask(Parse(value), pattern, len(opts) > 0 && opts[0].Pad)
}

// IsValid validates a 44-character DF-e access key, with any of the separators
// (whitespace, '.', '-' and '/') between its groups of 4 and with or without
// the XML Id prefix. The issuer's CNPJ may be alphanumeric. The cUF must be a
// state, the month 1 to 12, the model one of the supported ones, the document
// number not all zeros, the emission type (tpEmis) one the model has, the
// numeric code (cNF, models 55/65 only per MOC rule B03-10) not trivially
// guessable, and the check digit (modulus 11 over the first 43 characters)
// must match.
func IsValid(value string) bool {
	body := helpers.TrimSpace(stripPrefix(value))
	if !maskRegex.MatchString(body) {
		return false
	}
	key := helpers.OnlyAlphanumeric(body)
	if !keyRegex.MatchString(key) {
		return false
	}

	if state.GetByIbgeCode(key[:2]) == nil {
		return false
	}
	if month := key[4:6]; month < "01" || month > "12" {
		return false
	}

	model, number := key[20:22], key[25:34]
	types, ok := emissionTypes[model]
	if !ok || !strings.Contains(types, key[34:35]) {
		return false
	}
	if number == "000000000" {
		return false
	}
	if (model == "55" || model == "65") && isForbiddenCode(key[35:43], number) {
		return false
	}
	return helpers.Mod11CheckDigit(key[:43]) == int(key[43]-'0')
}

// isForbiddenCode implements MOC rule B03-10: the numeric code (cNF) must not
// have a repeated digit, be an ascending sequence (that wraps, e.g.
// "89012345") or equal the document number (nNF).
func isForbiddenCode(code, number string) bool {
	if "0"+code == number {
		return true
	}
	repeated, ascending := true, true
	for i := 1; i < len(code); i++ {
		step := (code[i] - code[i-1] + 10) % 10
		repeated = repeated && step == 0
		ascending = ascending && step == 1
	}
	return repeated || ascending
}

// Info is the parsed DF-e access key.
type Info struct {
	StateCode string
	Year      int
	Month     int
	// TaxID has the 14 characters of the issuer's CNPJ, or its CPF
	// left-padded with zeros.
	TaxID        string
	Model        string
	Series       int
	Number       int
	EmissionType int
	// Code is the numeric code (cNF): 7 digits for NFCom (62) and NF3e (66),
	// 8 for the other models.
	Code       string
	CheckDigit int
	// AuthorizationSite is the site of the authorizer (nSiteAutoriz), 0 to 9,
	// that only NFCom (62) and NF3e (66) keys have; nil for the other models.
	AuthorizationSite *int
}

// GetInfo parses the access key into its fields; returns nil when the
// key is not valid (same rules as IsValid).
func GetInfo(value string) *Info {
	if !IsValid(value) {
		return nil
	}
	key := Parse(value)

	year, _ := strconv.Atoi(key[2:4])
	month, _ := strconv.Atoi(key[4:6])
	series, _ := strconv.Atoi(key[22:25])
	number, _ := strconv.Atoi(key[25:34])

	info := &Info{
		StateCode:    state.GetByIbgeCode(key[:2]).Code,
		Year:         2000 + year,
		Month:        month,
		TaxID:        key[6:20],
		Model:        key[20:22],
		Series:       series,
		Number:       number,
		EmissionType: int(key[34] - '0'),
		Code:         key[35:43],
		CheckDigit:   int(key[43] - '0'),
	}
	if info.Model == "62" || info.Model == "66" {
		site := int(key[35] - '0')
		info.AuthorizationSite = &site
		info.Code = key[36:43]
	}
	return info
}
