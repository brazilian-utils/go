package cpf

import "github.com/brazilian-utils/go/helpers"

// statesByFiscalRegion maps the 9th digit to the states of the fiscal
// region (Região Fiscal) of the Receita Federal it stands for.
var statesByFiscalRegion = map[byte][]string{
	'0': {"RS"},
	'1': {"DF", "GO", "MT", "MS", "TO"},
	'2': {"AC", "AP", "AM", "PA", "RO", "RR"},
	'3': {"CE", "MA", "PI"},
	'4': {"AL", "PB", "PE", "RN"},
	'5': {"BA", "SE"},
	'6': {"MG"},
	'7': {"ES", "RJ"},
	'8': {"SP"},
	'9': {"PR", "SC"},
}

// Info is the parsed CPF.
type Info struct {
	// Base is the first 8 digits.
	Base string `json:"base"`
	// FiscalRegion is the 9th digit, the fiscal region that issued the
	// number.
	FiscalRegion string `json:"fiscalRegion"`
	// States has the 2-letter codes of the states of the fiscal region.
	States      []string `json:"states"`
	CheckDigits string   `json:"checkDigits"`
}

// GetInfo parses a CPF into its fields; returns nil when it is not valid
// (same rules as IsValid).
func GetInfo(value string) *Info {
	if !IsValid(value) {
		return nil
	}
	digits := helpers.OnlyNumbers(value)
	return &Info{
		Base:         digits[:8],
		FiscalRegion: digits[8:9],
		States:       append([]string{}, statesByFiscalRegion[digits[8]]...),
		CheckDigits:  digits[9:],
	}
}
