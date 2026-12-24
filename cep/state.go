package cep

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/brazilian-utils/go/helpers"
	"github.com/brazilian-utils/go/state"
)

// cepRange is a block of CEPs the Correios assign to a state.
type cepRange struct {
	// ibgeCode is the 2-digit IBGE code of the state.
	ibgeCode   int
	start, end int
}

// ranges are the answers of the Correios "Busca Faixa de CEP" search
// (https://buscacepinter.correios.com.br/app/faixa_cep_uf_localidade/index.php)
// for each state.
var ranges = []cepRange{
	{35, 1_000_000, 19_999_999},  // SP
	{33, 20_000_000, 28_999_999}, // RJ
	{32, 29_000_000, 29_999_999}, // ES
	{31, 30_000_000, 39_999_999}, // MG
	{29, 40_000_000, 48_999_999}, // BA
	{28, 49_000_000, 49_999_999}, // SE
	{26, 50_000_000, 56_999_999}, // PE
	{27, 57_000_000, 57_999_999}, // AL
	{25, 58_000_000, 58_999_999}, // PB
	{24, 59_000_000, 59_999_999}, // RN
	{23, 60_000_000, 63_999_999}, // CE
	{22, 64_000_000, 64_999_999}, // PI
	{21, 65_000_000, 65_999_999}, // MA
	{15, 66_000_000, 68_899_999}, // PA
	{16, 68_900_000, 68_999_999}, // AP
	{13, 69_000_000, 69_299_999}, // AM
	{14, 69_300_000, 69_399_999}, // RR
	{13, 69_400_000, 69_899_999}, // AM
	{12, 69_900_000, 69_999_999}, // AC
	{53, 70_000_000, 72_799_999}, // DF
	{52, 72_800_000, 72_999_999}, // GO
	{53, 73_000_000, 73_699_999}, // DF
	{52, 73_700_000, 76_799_999}, // GO
	{11, 76_800_000, 76_999_999}, // RO
	{17, 77_000_000, 77_999_999}, // TO
	{51, 78_000_000, 78_899_999}, // MT
	{50, 79_000_000, 79_999_999}, // MS
	{41, 80_000_000, 87_999_999}, // PR
	{42, 88_000_000, 89_999_999}, // SC
	{43, 90_000_000, 99_999_999}, // RS
}

var maskedCEPRegex = regexp.MustCompile(`^\d{2}` + helpers.Separators + `\d{3}` + helpers.Separators + `\d{3}$`)

// GetState returns the state a CEP belongs to, by the ranges the Correios
// assign to each state, without any network request. value may be a string,
// with or without the mask, or a non-negative integer. Returns nil when it
// is not a CEP or no state has it. A CEP inside a range is not necessarily
// in use.
func GetState(value interface{}) *state.State {
	raw, ok := helpers.LookupString(value)
	if !ok {
		return nil
	}
	trimmed := strings.TrimSpace(raw)
	if !maskedCEPRegex.MatchString(trimmed) {
		return nil
	}
	n, _ := strconv.Atoi(helpers.OnlyNumbers(trimmed))
	for _, r := range ranges {
		if n >= r.start && n <= r.end {
			return state.GetByIbgeCode(r.ibgeCode)
		}
	}
	return nil
}
