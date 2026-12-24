// Package cbo looks up a CBO (Classificação Brasileira de Ocupações)
// code in the official CBO 2002 occupation table.
package cbo

import (
	_ "embed"
	"encoding/json"
	"regexp"

	"github.com/brazilian-utils/go/helpers"
)

//go:generate go run ../internal/generate/cbo

//go:embed data.json
var rawData []byte

const cboSize = 6

// Cbo is one entry of the official CBO 2002 occupation table.
type Cbo struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type sourceFile struct {
	Data []Cbo `json:"data"`
}

var byCode map[string]Cbo

func init() {
	var src sourceFile
	if err := json.Unmarshal(rawData, &src); err != nil {
		panic("cbo: failed to parse embedded data.json: " + err.Error())
	}
	byCode = make(map[string]Cbo, len(src.Data))
	for _, c := range src.Data {
		byCode[c.Code] = c
	}
}

var codeRegex = regexp.MustCompile(`^\d{4}` + helpers.Separators + `\d{2}$`)

// normalize accepts the 6 digits, the "NNNN-NN" mask (any separators
// between the groups) or a non-negative integer; bare digits are
// left-padded to 6, a masked value is read as written.
func normalize(value interface{}) (string, bool) {
	code, ok := helpers.PadLookupCode(value, cboSize)
	if !ok || !codeRegex.MatchString(code) {
		return "", false
	}
	return helpers.OnlyNumbers(code), true
}

// IsValid checks whether a CBO code exists in the official table.
func IsValid(value interface{}) bool {
	code, ok := normalize(value)
	if !ok {
		return false
	}
	_, found := byCode[code]
	return found
}

// Get looks a CBO code up and returns its code and official title;
// returns nil for an unknown code or a value not in an accepted form.
func Get(value interface{}) *Cbo {
	code, ok := normalize(value)
	if !ok {
		return nil
	}
	c, found := byCode[code]
	if !found {
		return nil
	}
	copied := c
	return &copied
}

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to 6 digits first.
	Pad bool
}

// Format formats a CBO code with the mask "NNNN-NN"; only the structure
// changes (use IsValid to check the code). Masks as far as the digits go.
func Format(value interface{}, opts ...FormatOptions) string {
	return helpers.MaskDigits(value, "0000-00", len(opts) > 0 && opts[0].Pad)
}

// Parse removes CBO formatting and keeps only digits, capped to 6
// digits. Nothing is left-padded.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, cboSize)
}
