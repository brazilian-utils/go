// Package nbs formats, parses, validates and looks up an NBS 2.0
// (Nomenclatura Brasileira de Serviços, Intangíveis e outras Operações que
// Produzam Variações no Patrimônio) code in the official table.
package nbs

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

//go:generate go run ../internal/generate/nbs

//go:embed data.json
var rawData []byte

const nbsSize = 9

const pattern = "0.0000.00.00"

// Nbs is one entry of the official NBS 2.0 table.
type Nbs struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type sourceFile struct {
	Data []Nbs `json:"data"`
}

var byCode map[string]Nbs

func init() {
	var src sourceFile
	if err := json.Unmarshal(rawData, &src); err != nil {
		panic("nbs: failed to parse embedded data.json: " + err.Error())
	}
	byCode = make(map[string]Nbs, len(src.Data))
	for _, e := range src.Data {
		byCode[e.Code] = e
	}
}

var codeRegex = regexp.MustCompile(`^\d` + helpers.Separators + `\d{4}` + helpers.Separators + `\d{2}` + helpers.Separators + `\d{2}$`)

// normalize accepts the 9 digits, the "N.NNNN.NN.NN" mask (any separators
// between the groups) or a non-negative integer. Nothing is padded: every
// code starts with 1, so a shorter value is a heading or an incomplete
// code.
func normalize(value interface{}) (string, bool) {
	raw, ok := helpers.LookupString(value)
	if !ok || !codeRegex.MatchString(strings.TrimSpace(raw)) {
		return "", false
	}
	return helpers.OnlyNumbers(raw), true
}

// IsValid checks whether an NBS code exists in the official table. Chapter,
// position and subposition headings are not complete codes and are
// rejected.
func IsValid(value interface{}) bool {
	return Get(value) != nil
}

// Get looks an NBS code up and returns its code and official description;
// returns nil for a heading, an unknown code or a value not in an accepted
// form.
func Get(value interface{}) *Nbs {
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

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to 9 digits first.
	Pad bool
}

// Format formats an NBS code with the mask "N.NNNN.NN.NN"; only the
// structure changes (use IsValid to check the code). Masks as far as the
// digits go.
func Format(value interface{}, opts ...FormatOptions) string {
	return helpers.MaskDigits(value, pattern, len(opts) > 0 && opts[0].Pad)
}

// Parse removes NBS formatting and keeps only digits, capped to 9 digits.
// Nothing is left-padded.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, nbsSize)
}
