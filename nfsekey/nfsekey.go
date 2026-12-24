// Package nfsekey parses and validates the access key (chave de acesso) of
// a national NFS-e (Nota Fiscal de Serviço eletrônica).
package nfsekey

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/brazilian-utils/go/cnpj"
	"github.com/brazilian-utils/go/cpf"
	"github.com/brazilian-utils/go/helpers"
	"github.com/brazilian-utils/go/state"
)

const keySize = 50

// keyRegex splits the key into its fields: municipality (7), generator
// environment (1), tax id type (1), tax id (14), number (13), year and
// month (4), numeric code (9) and check digit (1), after the optional
// "NFS" prefix of the XML Id.
var keyRegex = regexp.MustCompile(`(?i)^(?:nfs)?(` + strings.Join([]string{
	`\d{7}`, `[12]`, `[12]`, `[0-9A-Z]{14}`, `\d{13}`, `\d{4}`, `\d{9}`, `\d`,
}, `)`+helpers.Separators+`(`) + `)$`)

// Info is the parsed NFS-e access key.
type Info struct {
	// MunicipalityCode is the 7-digit IBGE code of the issuing
	// municipality.
	MunicipalityCode string `json:"municipalityCode"`
	StateCode        string `json:"stateCode"`
	// GeneratorEnvironment is 1 (the system of the municipality) or 2
	// (the national system).
	GeneratorEnvironment int `json:"generatorEnvironment"`
	// TaxIDType is "cpf" or "cnpj".
	TaxIDType string `json:"taxIdType"`
	// TaxID is the CPF or the CNPJ (which may be alphanumeric) of the
	// issuer, unformatted.
	TaxID  string `json:"taxId"`
	Number int64  `json:"number"`
	Year   int    `json:"year"`
	Month  int    `json:"month"`
	// Code is the 9-digit random code.
	Code       string `json:"code"`
	CheckDigit int    `json:"checkDigit"`
}

// GetInfo parses an NFS-e access key into its fields; returns nil whenever
// IsValid would return false.
func GetInfo(value string) *Info {
	fields := keyRegex.FindStringSubmatch(strings.TrimSpace(value))
	if fields == nil {
		return nil
	}
	fields = fields[1:]

	municipality := fields[0]
	uf := state.GetByIbgeCode(municipality[:2])
	if uf == nil {
		return nil
	}

	taxIDType, taxID := "cnpj", strings.ToUpper(fields[3])
	if fields[2] == "1" {
		// A CPF is padded with 3 zeros to the 14 positions of the field.
		if !strings.HasPrefix(taxID, "000") || !helpers.IsDigits(taxID) || !cpf.IsValid(taxID[3:]) {
			return nil
		}
		taxIDType, taxID = "cpf", taxID[3:]
	} else if !isValidCNPJ(taxID) {
		return nil
	}

	environment, _ := strconv.Atoi(fields[1])
	number, _ := strconv.ParseInt(fields[4], 10, 64)
	year, _ := strconv.Atoi(fields[5][:2])
	month, _ := strconv.Atoi(fields[5][2:])
	checkDigit, _ := strconv.Atoi(fields[7])
	if number == 0 || month < 1 || month > 12 {
		return nil
	}
	key := strings.ToUpper(strings.Join(fields, ""))
	if helpers.Mod11CheckDigit(key[:keySize-1]) != checkDigit {
		return nil
	}

	return &Info{
		MunicipalityCode:     municipality,
		StateCode:            uf.Code,
		GeneratorEnvironment: environment,
		TaxIDType:            taxIDType,
		TaxID:                taxID,
		Number:               number,
		Year:                 2000 + year,
		Month:                month,
		Code:                 fields[6],
		CheckDigit:           checkDigit,
	}
}

// isValidCNPJ validates a numeric or alphanumeric CNPJ. The version 2 of
// cnpj.IsValid does not reject the repeated digits the version 1 does.
func isValidCNPJ(value string) bool {
	if helpers.IsDigits(value) {
		return cnpj.IsValid(value)
	}
	return cnpj.IsValid(value, cnpj.IsValidOptions{Version: 2})
}

// IsValid validates the 50-character access key of a national NFS-e: the
// state of the municipality, the generator environment, the CPF or CNPJ of
// the issuer, the number, the month and the modulus 11 check digit. The
// "NFS" prefix of the XML Id and separators between the fields are
// accepted.
func IsValid(value string) bool {
	return GetInfo(value) != nil
}

// Parse removes the formatting of an NFS-e access key and keeps only
// letters and digits, upper-cased, without the leading letters (the "NFS"
// prefix of the XML Id), capped to 50 characters.
func Parse(value interface{}) string {
	raw, ok := helpers.LookupString(value)
	if !ok {
		return ""
	}
	key := strings.TrimLeft(helpers.OnlyAlphanumeric(raw), "ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	if len(key) > keySize {
		key = key[:keySize]
	}
	return key
}
