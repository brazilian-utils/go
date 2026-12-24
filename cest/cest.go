// Package cest formats, parses, validates and looks up a CEST (Código
// Especificador da Substituição Tributária) code in the annexes of
// Convênio ICMS 142/18 in force.
package cest

import (
	_ "embed"
	"encoding/json"
	"regexp"

	"github.com/brazilian-utils/go/helpers"
)

//go:generate go run ../internal/generate/cest

//go:embed data.json
var rawData []byte

const cestSize = 7

const pattern = "00.000.00"

// Cest is one entry of the official CEST table.
type Cest struct {
	Code        string `json:"code"`
	Description string `json:"description"`
	// Segment is the name of the goods segment the code belongs to (its
	// first 2 digits).
	Segment string `json:"segment"`
}

type sourceFile struct {
	Data []Cest `json:"data"`
}

var byCode map[string]Cest

func init() {
	var src sourceFile
	if err := json.Unmarshal(rawData, &src); err != nil {
		panic("cest: failed to parse embedded data.json: " + err.Error())
	}
	byCode = make(map[string]Cest, len(src.Data))
	for _, e := range src.Data {
		byCode[e.Code] = e
	}
}

var codeRegex = regexp.MustCompile(`^\d{2}` + helpers.Separators + `\d{3}` + helpers.Separators + `\d{2}$`)

// normalize accepts the 7 digits, the "NN.NNN.NN" mask (any separators
// between the groups) or a non-negative integer; bare digits are
// left-padded to 7, a masked value is read as written.
func normalize(value interface{}) (string, bool) {
	code, ok := helpers.PadLookupCode(value, cestSize)
	if !ok || !codeRegex.MatchString(code) {
		return "", false
	}
	return helpers.OnlyNumbers(code), true
}

// IsValid checks whether a CEST code exists in the official table.
func IsValid(value interface{}) bool {
	return Get(value) != nil
}

// Get looks a CEST code up and returns its code, description and segment;
// returns nil for an unknown code or a value not in an accepted form.
func Get(value interface{}) *Cest {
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
	// Pad left-pads the value with zeros to 7 digits first.
	Pad bool
}

// Format formats a CEST code with the mask "NN.NNN.NN"; only the
// structure changes (use IsValid to check the code). Masks as far as the
// digits go.
func Format(value interface{}, opts ...FormatOptions) string {
	return helpers.MaskDigits(value, pattern, len(opts) > 0 && opts[0].Pad)
}

// Parse removes CEST formatting and keeps only digits, capped to 7
// digits. Nothing is left-padded.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, cestSize)
}
