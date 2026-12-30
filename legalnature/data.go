package legalnature

import (
	_ "embed"
	"encoding/json"
	"sort"
)

//go:generate go run ../internal/generate/legalnature

//go:embed data.json
var rawData []byte

// Category is the CONCLA category a legal nature code belongs to (given by
// the first digit of the code).
type Category struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}

// LegalNature is one entry of the CONCLA/IBGE Natureza Jurídica 2021 table.
type LegalNature struct {
	Code        string   `json:"code"`
	Description string   `json:"description"`
	Category    Category `json:"category"`
	Legacy      bool     `json:"legacy"`
	CurrentCode *string  `json:"currentCode,omitempty"`
}

// clone copies CurrentCode as well, so that the caller cannot change the table.
func (ln LegalNature) clone() LegalNature {
	if ln.CurrentCode != nil {
		code := *ln.CurrentCode
		ln.CurrentCode = &code
	}
	return ln
}

type sourceFile struct {
	Data    []LegalNature `json:"data"`
	Retired []LegalNature `json:"retired"`
}

var (
	// all has the codes in force and the retired ones, sorted by code.
	all     []LegalNature
	inForce []LegalNature
	byCode  map[string]LegalNature
)

func init() {
	var src sourceFile
	if err := json.Unmarshal(rawData, &src); err != nil {
		panic("legalnature: failed to parse embedded data.json: " + err.Error())
	}

	inForce = src.Data
	all = append(append([]LegalNature{}, src.Data...), src.Retired...)
	sort.Slice(all, func(i, j int) bool { return all[i].Code < all[j].Code })

	byCode = make(map[string]LegalNature, len(all))
	for _, ln := range all {
		byCode[ln.Code] = ln
	}
}
