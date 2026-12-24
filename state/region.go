package state

import (
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

// Region is one of the five regions the IBGE divides Brazil into.
type Region struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	IBGECode int    `json:"ibgeCode"`
}

var regions = []Region{
	{"N", "Norte", 1},
	{"NE", "Nordeste", 2},
	{"SE", "Sudeste", 3},
	{"S", "Sul", 4},
	{"CO", "Centro-Oeste", 5},
}

// Capital is the municipality that is the capital of a state.
type Capital struct {
	// Code is the 7-digit IBGE code of the municipality.
	Code      string `json:"code"`
	Name      string `json:"name"`
	StateCode string `json:"stateCode"`
}

var capitals = map[string]Capital{
	"AC": {"1200401", "Rio Branco", "AC"},
	"AL": {"2704302", "Maceió", "AL"},
	"AM": {"1302603", "Manaus", "AM"},
	"AP": {"1600303", "Macapá", "AP"},
	"BA": {"2927408", "Salvador", "BA"},
	"CE": {"2304400", "Fortaleza", "CE"},
	"DF": {"5300108", "Brasília", "DF"},
	"ES": {"3205309", "Vitória", "ES"},
	"GO": {"5208707", "Goiânia", "GO"},
	"MA": {"2111300", "São Luís", "MA"},
	"MG": {"3106200", "Belo Horizonte", "MG"},
	"MS": {"5002704", "Campo Grande", "MS"},
	"MT": {"5103403", "Cuiabá", "MT"},
	"PA": {"1501402", "Belém", "PA"},
	"PB": {"2507507", "João Pessoa", "PB"},
	"PE": {"2611606", "Recife", "PE"},
	"PI": {"2211001", "Teresina", "PI"},
	"PR": {"4106902", "Curitiba", "PR"},
	"RJ": {"3304557", "Rio de Janeiro", "RJ"},
	"RN": {"2408102", "Natal", "RN"},
	"RO": {"1100205", "Porto Velho", "RO"},
	"RR": {"1400100", "Boa Vista", "RR"},
	"RS": {"4314902", "Porto Alegre", "RS"},
	"SC": {"4205407", "Florianópolis", "SC"},
	"SE": {"2800308", "Aracaju", "SE"},
	"SP": {"3550308", "São Paulo", "SP"},
	"TO": {"1721000", "Palmas", "TO"},
}

// GetRegions returns the five Brazilian regions, in the order of their
// IBGE codes.
func GetRegions() []Region {
	result := make([]Region, len(regions))
	copy(result, regions)
	return result
}

// ListByRegion returns the states of a region from its code ("N", "NE",
// "SE", "S" or "CO"), sorted by name; the match ignores case and
// surrounding whitespace. Returns an empty list when no region matches.
func ListByRegion(regionCode string) []State {
	regionCode = strings.ToUpper(helpers.TrimSpace(regionCode))
	result := []State{}
	for _, s := range all {
		if s.RegionCode == regionCode {
			result = append(result, s)
		}
	}
	return result
}

// GetCapital returns the capital of a state from its two-letter code; the
// match ignores case and surrounding whitespace. Returns nil when no state
// matches.
func GetCapital(stateCode string) *Capital {
	c, ok := capitals[strings.ToUpper(helpers.TrimSpace(stateCode))]
	if !ok {
		return nil
	}
	return &c
}
