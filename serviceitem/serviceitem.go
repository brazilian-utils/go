// Package serviceitem validates and looks up a subitem of the service list
// (lista de serviços) annexed to Lei Complementar 116/2003, the one the
// ISS is charged on.
package serviceitem

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

//go:generate go run ../internal/generate/serviceitem

//go:embed data.json
var rawData []byte

const itemSize = 4

// ServiceItem is one subitem in force of the service list.
type ServiceItem struct {
	// Code is the subitem as the law prints it, e.g. "1.01" or "14.05".
	Code        string `json:"code"`
	Description string `json:"description"`
}

type sourceFile struct {
	Data []ServiceItem `json:"data"`
}

var byCode map[string]ServiceItem

func init() {
	var src sourceFile
	if err := json.Unmarshal(rawData, &src); err != nil {
		panic("serviceitem: failed to parse embedded data.json: " + err.Error())
	}
	byCode = make(map[string]ServiceItem, len(src.Data))
	for _, e := range src.Data {
		digits := e.Code
		item, _ := strconv.Atoi(digits[:2])
		e.Code = strconv.Itoa(item) + "." + digits[2:]
		byCode[digits] = e
	}
}

var codeRegex = regexp.MustCompile(`^\d{1,2}` + helpers.Separators + `\d{2}$`)

// normalize accepts the subitem with or without the separator and the
// leading zero ("1.01", "01.01", "0101", "101") or a non-negative integer.
func normalize(value interface{}) (string, bool) {
	raw, ok := helpers.LookupString(value)
	if !ok || !codeRegex.MatchString(strings.TrimSpace(raw)) {
		return "", false
	}
	return helpers.PadLeft(helpers.OnlyNumbers(raw), itemSize), true
}

// IsValid checks whether a subitem is in force in the service list. Item
// headings (e.g. "1") and vetoed subitems are rejected.
func IsValid(value interface{}) bool {
	return Get(value) != nil
}

// Get looks a subitem up and returns its code, as the law prints it, and
// its description; returns nil for a heading, a vetoed or unknown subitem
// or a value not in an accepted form.
func Get(value interface{}) *ServiceItem {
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
