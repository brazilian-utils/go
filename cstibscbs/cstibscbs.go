// Package cstibscbs validates and looks up a CST-IBS/CBS (Código de
// Situação Tributária do IBS e da CBS) in the official table of the Portal
// Nacional da NF-e.
package cstibscbs

import (
	_ "embed"
	"encoding/json"

	"github.com/brazilian-utils/go/helpers"
)

//go:generate go run ../internal/generate/ibscbs

//go:embed data.json
var rawData []byte

const cstSize = 3

// CstIbsCbs is one entry of the official CST-IBS/CBS table.
type CstIbsCbs struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type sourceFile struct {
	Data []CstIbsCbs `json:"data"`
}

var byCode map[string]CstIbsCbs

func init() {
	var src sourceFile
	if err := json.Unmarshal(rawData, &src); err != nil {
		panic("cstibscbs: failed to parse embedded data.json: " + err.Error())
	}
	byCode = make(map[string]CstIbsCbs, len(src.Data))
	for _, e := range src.Data {
		byCode[e.Code] = e
	}
}

// normalize accepts the 3 digits or a non-negative integer, left-padded
// to 3 digits. The code has no mask.
func normalize(value interface{}) (string, bool) {
	return helpers.PadLookupCode(value, cstSize)
}

// IsValid checks whether a CST-IBS/CBS code exists in the official table.
func IsValid(value interface{}) bool {
	return Get(value) != nil
}

// Get looks a CST-IBS/CBS code up and returns its code and official
// description; returns nil for an unknown code or a value not in an
// accepted form.
func Get(value interface{}) *CstIbsCbs {
	code, ok := normalize(value)
	if !ok {
		return nil
	}
	e, found := byCode[code]
	if !found {
		return nil
	}
	return &e
}
