package municipality

import (
	"regexp"
	"strings"
	"sync"

	"github.com/brazilian-utils/go/areacode"
	"github.com/brazilian-utils/go/helpers"
	"github.com/brazilian-utils/go/text"
)

// nameKey identifies a municipality: names repeat across states.
type nameKey struct {
	name      string
	stateCode string
}

// codeByName is built on the first use, so that importing the package for
// the other lookups does not pay for it.
var codeByName = sync.OnceValue(func() map[nameKey]string {
	index := make(map[nameKey]string, len(all))
	for _, m := range all {
		index[nameKey{normalizeName(m.Name), m.StateCode}] = m.Code
	}
	return index
})

var spaceRegex = regexp.MustCompile(`[` + helpers.Whitespace + `]+`)

// normalizeName drops accents, case, repeated whitespace and the variants of
// the apostrophe.
func normalizeName(name string) string {
	name = strings.ToUpper(apostrophes.Replace(text.RemoveAccents(name)))
	name = strings.ReplaceAll(name, "ß", "SS")
	return spaceRegex.ReplaceAllString(helpers.TrimSpace(name), " ")
}

// apostrophes writes the variants of the apostrophe the way the names do.
var apostrophes = strings.NewReplacer("’", "'", "‘", "'", "´", "'", "`", "'")

// GetCodeByNameParams carries the name and the state of the municipality
// to look up.
type GetCodeByNameParams struct {
	// MunicipalityName is the name; accents, case, repeated whitespace
	// and the kind of apostrophe are ignored.
	MunicipalityName string
	// StateCode is the 2-letter code of its state, case-insensitive. It is
	// required: the same name may exist in more than one state.
	StateCode string
}

// GetCodeByName returns the 7-digit IBGE code of a municipality from its
// name and state. Returns nil when no municipality matches.
func GetCodeByName(params GetCodeByNameParams) *string {
	stateCode := strings.ToUpper(helpers.TrimSpace(params.StateCode))
	code, ok := codeByName()[nameKey{normalizeName(params.MunicipalityName), stateCode}]
	if !ok {
		return nil
	}
	return &code
}

// ListByAreaCode returns the municipalities served by a DDD (area code),
// given as a string, whose other characters are ignored, or as a
// non-negative integer: those of the main state of the DDD first, then
// those of the other states it serves, each state sorted by name. Returns
// an empty list for a DDD not in use.
func ListByAreaCode(areaCode interface{}) []Municipality {
	result := []Municipality{}
	raw, ok := helpers.LookupString(areaCode)
	if !ok {
		return result
	}
	info := areacode.GetInfo(strings.TrimLeft(helpers.OnlyNumbers(raw), "0"))
	if info == nil {
		return result
	}
	for _, stateCode := range info.StateCodes {
		for _, m := range all {
			if m.StateCode != stateCode {
				continue
			}
			if ddd := areacode.GetByMunicipalityCode(m.Code); ddd != nil && *ddd == info.AreaCode {
				result = append(result, m)
			}
		}
	}
	return result
}
