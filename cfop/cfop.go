// Package cfop looks up a CFOP (Código Fiscal de Operações e
// Prestações) code in the consolidated Anexo II of Convênio SINIEF s/nº
// 1970 in force.
package cfop

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

//go:embed data.json
var rawData []byte

const cfopSize = 4

// Cfop is one entry of the official CFOP table.
type Cfop struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type sourceFile struct {
	Data []Cfop `json:"data"`
}

var byCode map[string]Cfop

func init() {
	var src sourceFile
	if err := json.Unmarshal(rawData, &src); err != nil {
		panic("cfop: failed to parse embedded data.json: " + err.Error())
	}
	byCode = make(map[string]Cfop, len(src.Data))
	for _, c := range src.Data {
		byCode[c.Code] = c
	}
}

var codeRegex = regexp.MustCompile(`^\d` + helpers.Separators + `\d{3}$`)

// normalize accepts the 4 digits, the "N.NNN" mask (any separators between
// the groups) or a non-negative integer. Nothing is padded: no code starts
// with 0.
func normalize(value interface{}) (string, bool) {
	raw, ok := helpers.LookupString(value)
	if !ok || !codeRegex.MatchString(strings.TrimSpace(raw)) {
		return "", false
	}
	return helpers.OnlyNumbers(raw), true
}

// IsValid checks whether a CFOP code exists in the official table. Group
// and subgroup headings are not operable codes and are rejected.
func IsValid(value interface{}) bool {
	code, ok := normalize(value)
	if !ok {
		return false
	}
	_, found := byCode[code]
	return found
}

// Get looks a CFOP code up and returns its code and description; returns
// nil for a heading, an unknown code or a value not in an accepted form.
func Get(value interface{}) *Cfop {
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
	// Pad left-pads the value with zeros to 4 digits first.
	Pad bool
}

// Format formats a CFOP code with the mask "N.NNN"; only the structure
// changes (use IsValid to check the code). Masks as far as the digits go.
func Format(value interface{}, opts ...FormatOptions) string {
	return helpers.MaskDigits(value, "0.000", len(opts) > 0 && opts[0].Pad)
}

// Parse removes CFOP formatting and keeps only digits, capped to 4
// digits. Nothing is left-padded.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, cfopSize)
}
