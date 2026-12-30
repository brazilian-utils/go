// Package cid10 formats, parses, validates and looks up a CID-10
// (Classificação Estatística Internacional de Doenças e Problemas
// Relacionados à Saúde, 10th revision) code in the DATASUS table.
package cid10

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strings"
	"sync"

	"github.com/brazilian-utils/go/helpers"
)

//go:generate go run ../internal/generate/cid10

//go:embed data.json
var rawData []byte

const cid10Size = 4

const pattern = "000.0"

// Cid10 is one entry of the CID-10 table: a 3-character category or a
// 4-character subcategory.
type Cid10 struct {
	// Code has no dot, e.g. "A000".
	Code        string `json:"code"`
	Description string `json:"description"`
}

type sourceFile struct {
	Data []Cid10 `json:"data"`
}

// table reads the embedded data on the first lookup: it is over 1 MB, too
// much to parse in the start-up of a program that may never use it.
var table = sync.OnceValue(func() map[string]Cid10 {
	var src sourceFile
	if err := json.Unmarshal(rawData, &src); err != nil {
		panic("cid10: failed to parse embedded data.json: " + err.Error())
	}
	byCode := make(map[string]Cid10, len(src.Data))
	for _, e := range src.Data {
		byCode[e.Code] = e
	}
	return byCode
})

var codeRegex = regexp.MustCompile(`^[A-Za-z]\d{2}(?:\.?\d)?$`)

// IsValid checks whether a CID-10 category ("A00") or subcategory ("A000"
// or "A00.0"), in any case, exists in the DATASUS table.
func IsValid(value string) bool {
	return Get(value) != nil
}

// Get looks a CID-10 category or subcategory up and returns its code,
// without the dot, and its description; returns nil for an unknown code or
// a value not in an accepted form.
func Get(value string) *Cid10 {
	trimmed := strings.TrimSpace(value)
	if !codeRegex.MatchString(trimmed) {
		return nil
	}
	e, found := table()[Parse(trimmed)]
	if !found {
		return nil
	}
	return &e
}

// Format formats a CID-10 code as it is printed: upper case, with a dot
// before the fourth character ("A00.0"). Only the structure changes (use
// IsValid to check the code). Masks as far as the characters go.
func Format(value string) string {
	return helpers.Mask(Parse(value), pattern, false)
}

// Parse removes CID-10 formatting and keeps only letters and digits,
// upper-cased, capped to 4 characters.
func Parse(value string) string {
	code := helpers.OnlyAlphanumeric(value)
	if len(code) > cid10Size {
		code = code[:cid10Size]
	}
	return code
}
