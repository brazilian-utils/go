package areacode

import (
	_ "embed"
	"encoding/json"

	"github.com/brazilian-utils/go/helpers"
)

//go:embed municipalities.json
var rawMunicipalities []byte

const municipalityCodeSize = 7

type municipalitiesFile struct {
	Data map[string]int `json:"data"`
}

var byMunicipality map[string]int

func init() {
	var src municipalitiesFile
	if err := json.Unmarshal(rawMunicipalities, &src); err != nil {
		panic("areacode: failed to parse embedded municipalities.json: " + err.Error())
	}
	byMunicipality = src.Data
}

// GetByMunicipalityCode returns the DDD (area code) of a municipality from
// its 7-digit IBGE code (a string, whose other characters are ignored, or
// a non-negative integer). Returns nil when no municipality matches.
func GetByMunicipalityCode(code interface{}) *int {
	raw, ok := helpers.LookupString(code)
	if !ok {
		return nil
	}
	digits := helpers.OnlyNumbers(raw)
	if len(digits) != municipalityCodeSize {
		return nil
	}
	areaCode, ok := byMunicipality[digits]
	if !ok {
		return nil
	}
	return &areaCode
}
