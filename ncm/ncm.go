// Package ncm formats, parses and validates a NCM (Nomenclatura Comum do
// Mercosul) code against the current table published by Siscomex.
package ncm

import (
	_ "embed"
	"encoding/json"
	"regexp"

	"github.com/brazilian-utils/go/helpers"
)

//go:embed data.json
var rawData []byte

const ncmSize = 8

type entry struct {
	Code string `json:"code"`
}

type sourceFile struct {
	Data []entry `json:"data"`
}

var validCodes map[string]bool

func init() {
	var src sourceFile
	if err := json.Unmarshal(rawData, &src); err != nil {
		panic("ncm: failed to parse embedded data.json: " + err.Error())
	}
	validCodes = make(map[string]bool, len(src.Data))
	for _, e := range src.Data {
		validCodes[e.Code] = true
	}
}

var codeRegex = regexp.MustCompile(`^\d{4}` + helpers.Separators + `\d{2}` + helpers.Separators + `\d{2}$`)

// normalize accepts the 8 digits, the "NNNN.NN.NN" mask (any separators
// between the groups) or a non-negative integer; bare digits are
// left-padded to 8, a masked value is read as written.
func normalize(value interface{}) (string, bool) {
	code, ok := helpers.PadLookupCode(value, ncmSize)
	if !ok || !codeRegex.MatchString(code) {
		return "", false
	}
	return helpers.OnlyNumbers(code), true
}

// IsValid checks whether an NCM code exists in the current table. Bare
// digits are left-padded to 8; a masked value is read as written.
func IsValid(value interface{}) bool {
	code, ok := normalize(value)
	if !ok {
		return false
	}
	return validCodes[code]
}

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to 8 digits first.
	Pad bool
}

// Format formats an NCM code with the mask "NNNN.NN.NN"; only the
// structure changes (use IsValid to check the code). Masks as far as the
// digits go.
func Format(value interface{}, opts ...FormatOptions) string {
	return helpers.MaskDigits(value, "0000.00.00", len(opts) > 0 && opts[0].Pad)
}

// Parse removes NCM formatting and keeps only digits, capped to 8
// digits. Nothing is left-padded.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, ncmSize)
}
