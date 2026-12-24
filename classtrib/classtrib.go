// Package classtrib validates and looks up a cClassTrib (Código de
// Classificação Tributária do IBS e da CBS) in the official table of the
// Portal Nacional da NF-e.
package classtrib

import (
	_ "embed"
	"encoding/json"

	"github.com/brazilian-utils/go/helpers"
)

//go:generate go run ../internal/generate/ibscbs

//go:embed data.json
var rawData []byte

const (
	classTribSize = 6
	cstSize       = 3
)

// ClassTrib is one entry of the official cClassTrib table.
type ClassTrib struct {
	Code string `json:"code"`
	// Cst is the CST-IBS/CBS the classification belongs to (its first 3
	// digits).
	Cst string `json:"cst"`
	// Name is the short name the table gives for display.
	Name        string `json:"name"`
	Description string `json:"description"`
}

type sourceFile struct {
	Data []ClassTrib `json:"data"`
}

var byCode map[string]ClassTrib

func init() {
	var src sourceFile
	if err := json.Unmarshal(rawData, &src); err != nil {
		panic("classtrib: failed to parse embedded data.json: " + err.Error())
	}
	byCode = make(map[string]ClassTrib, len(src.Data))
	for _, e := range src.Data {
		byCode[e.Code] = e
	}
}

// normalize accepts the 6 digits or a non-negative integer, left-padded
// to 6 digits. The code has no mask.
func normalize(value interface{}) (string, bool) {
	return helpers.PadLookupCode(value, classTribSize)
}

// IsValidOptions controls IsValid.
type IsValidOptions struct {
	// Cst, when given, is the CST-IBS/CBS (a string or a non-negative
	// integer) the classification must belong to.
	Cst interface{}
}

// IsValid checks whether a cClassTrib exists in the official table and,
// with opts[0].Cst, belongs to that CST-IBS/CBS.
func IsValid(value interface{}, opts ...IsValidOptions) bool {
	e := Get(value)
	if e == nil {
		return false
	}
	if len(opts) == 0 || opts[0].Cst == nil {
		return true
	}
	cst, ok := helpers.PadLookupCode(opts[0].Cst, cstSize)
	return ok && cst == e.Cst
}

// Get looks a cClassTrib up and returns its code, CST, name and
// description; returns nil for an unknown code or a value not in an
// accepted form.
func Get(value interface{}) *ClassTrib {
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
