// Package cnae looks up a CNAE (Classificação Nacional de Atividades
// Econômicas) subclass code in the CNAE-Subclasses 2.3 table (the
// current subclass revision of CNAE 2.0).
package cnae

import (
	_ "embed"
	"encoding/json"
	"regexp"

	"github.com/brazilian-utils/go/helpers"
)

//go:embed data.json
var rawData []byte

const cnaeSize = 7

// Cnae is one entry of the official CNAE-Subclasses 2.3 table.
type Cnae struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

type sourceFile struct {
	Data []Cnae `json:"data"`
}

var byCode map[string]Cnae

func init() {
	var src sourceFile
	if err := json.Unmarshal(rawData, &src); err != nil {
		panic("cnae: failed to parse embedded data.json: " + err.Error())
	}
	byCode = make(map[string]Cnae, len(src.Data))
	for _, c := range src.Data {
		byCode[c.Code] = c
	}
}

var codeRegex = regexp.MustCompile(`^\d{4}` + helpers.Separators + `\d` + helpers.Separators + `\d{2}$`)

// normalize accepts the 7 digits, the "NNNN-N/NN" mask (any separators
// between the groups) or a non-negative integer; bare digits are
// left-padded to 7, a masked value is read as written.
func normalize(value interface{}) (string, bool) {
	code, ok := helpers.PadLookupCode(value, cnaeSize)
	if !ok || !codeRegex.MatchString(code) {
		return "", false
	}
	return helpers.OnlyNumbers(code), true
}

// IsValid checks whether a CNAE subclass code exists in the current
// table. Bare digits are left-padded to 7; a masked value is read as
// written.
func IsValid(value interface{}) bool {
	code, ok := normalize(value)
	if !ok {
		return false
	}
	_, found := byCode[code]
	return found
}

// Get looks a CNAE subclass code up and returns its code (7 bare digits)
// and official description; returns nil for an unknown code or a value
// not in an accepted form.
func Get(value interface{}) *Cnae {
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
	// Pad left-pads the value with zeros to 7 digits first.
	Pad bool
}

// Format formats a CNAE subclass code with the mask "NNNN-N/NN"; only
// the structure changes (use IsValid to check the code). Masks as far as
// the digits go. Returns an empty string when there is no digit at all.
func Format(value interface{}, opts ...FormatOptions) string {
	return helpers.MaskDigits(value, "0000-0/00", len(opts) > 0 && opts[0].Pad)
}

// Parse removes CNAE formatting and keeps only digits, capped to 7
// digits. Nothing is left-padded.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, cnaeSize)
}
