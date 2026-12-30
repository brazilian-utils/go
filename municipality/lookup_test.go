package municipality_test

import (
	"reflect"
	"testing"

	"github.com/brazilian-utils/go/municipality"
)

// getCodeByNameTests has the code of each municipality, or "" for none.
var getCodeByNameTests = []struct {
	input    municipality.GetCodeByNameParams
	expected string
}{
	{municipality.GetCodeByNameParams{MunicipalityName: "Conceição do Coité", StateCode: "Ba"}, "2908408"},
	{municipality.GetCodeByNameParams{MunicipalityName: "conceicao do coite", StateCode: "BA"}, "2908408"},
	{municipality.GetCodeByNameParams{MunicipalityName: "CONCEIÇÃO DO COITÉ", StateCode: "BA"}, "2908408"},
	{municipality.GetCodeByNameParams{MunicipalityName: "São Paulo", StateCode: "SP"}, "3550308"},
	{municipality.GetCodeByNameParams{MunicipalityName: "sao paulo", StateCode: "sp"}, "3550308"},
	{municipality.GetCodeByNameParams{MunicipalityName: "  sao  paulo ", StateCode: "SP"}, "3550308"},
	{municipality.GetCodeByNameParams{MunicipalityName: "sao\tpaulo", StateCode: "SP"}, "3550308"},
	{municipality.GetCodeByNameParams{MunicipalityName: "saopaulo", StateCode: "SP"}, ""},
	{municipality.GetCodeByNameParams{MunicipalityName: "Ceara-Mirim", StateCode: "RN"}, "2402600"},
	{municipality.GetCodeByNameParams{MunicipalityName: "Paßos", StateCode: "MG"}, "3147907"},
	{municipality.GetCodeByNameParams{MunicipalityName: "Santa Bárbara d'Oeste", StateCode: "SP"}, "3545803"},
	{municipality.GetCodeByNameParams{MunicipalityName: "Santa Bárbara d’Oeste", StateCode: "SP"}, "3545803"},
	{municipality.GetCodeByNameParams{MunicipalityName: "santa barbara d‘oeste", StateCode: "SP"}, "3545803"},
	{municipality.GetCodeByNameParams{MunicipalityName: "Santa Bárbara d´Oeste", StateCode: "SP"}, "3545803"},
	{municipality.GetCodeByNameParams{MunicipalityName: "Santa Bárbara d`Oeste", StateCode: "SP"}, "3545803"},
	{municipality.GetCodeByNameParams{MunicipalityName: "Santa Bárbara d Oeste", StateCode: "SP"}, ""},
	{municipality.GetCodeByNameParams{MunicipalityName: "São Paulo", StateCode: " Sp "}, "3550308"},
	{municipality.GetCodeByNameParams{MunicipalityName: "Bom Jesus", StateCode: "PI"}, "2201903"},
	{municipality.GetCodeByNameParams{MunicipalityName: "Bom Jesus", StateCode: "RS"}, "4302303"},
	{municipality.GetCodeByNameParams{MunicipalityName: "São Paulo", StateCode: "RJ"}, ""},
	{municipality.GetCodeByNameParams{MunicipalityName: "Município Inexistente", StateCode: "RS"}, ""},
	{municipality.GetCodeByNameParams{MunicipalityName: "São Paulo", StateCode: "XX"}, ""},
	{municipality.GetCodeByNameParams{MunicipalityName: "São Paulo", StateCode: ""}, ""},
	{municipality.GetCodeByNameParams{MunicipalityName: "São Paulo", StateCode: "SPX"}, ""},
	{municipality.GetCodeByNameParams{MunicipalityName: "", StateCode: "SP"}, ""},
	{municipality.GetCodeByNameParams{MunicipalityName: "   ", StateCode: "SP"}, ""},
}

func TestGetCodeByName(t *testing.T) {
	for _, table := range getCodeByNameTests {
		res := ""
		if code := municipality.GetCodeByName(table.input); code != nil {
			res = *code
		}
		if res != table.expected {
			t.Errorf("Failing for %+v \t Expected: %q | Received: %q", table.input, table.expected, res)
		}
	}
}

// listByAreaCodeTests has the codes of the entries, in order.
var listByAreaCodeTests = []struct {
	input    interface{}
	expected []string
}{
	{"(61)", []string{"5300108", "5200258", "5204003", "5205497", "5206206", "5208004", "5212501", "5215231", "5215603", "5217609", "5219753", "5221858", "5222203"}},
	{68, []string{"1200013", "1200054", "1200104", "1200138", "1200179", "1200203", "1200252", "1200302", "1200328", "1200336", "1200344", "1200351", "1200385", "1200807", "1200393", "1200401", "1200427", "1200435", "1200500", "1200450", "1200609", "1200708"}},
	{"20", []string{}},
	{"95", []string{"1400050", "1400027", "1400100", "1400159", "1400175", "1400209", "1400233", "1400282", "1400308", "1400407", "1400456", "1400472", "1400506", "1400605", "1400704"}},
	{"(0xx95)", []string{"1400050", "1400027", "1400100", "1400159", "1400175", "1400209", "1400233", "1400282", "1400308", "1400407", "1400456", "1400472", "1400506", "1400605", "1400704"}},
	{"", []string{}},
	{"DDD", []string{}},
	{-11, []string{}},
	{1.1, []string{}},
}

func TestListByAreaCode(t *testing.T) {
	for _, table := range listByAreaCodeTests {
		res := []string{}
		for _, e := range municipality.ListByAreaCode(table.input) {
			res = append(res, e.Code)
		}
		if !reflect.DeepEqual(res, table.expected) {
			t.Errorf("Failing for %#v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestGetCodeByNameWhitespace(t *testing.T) {
	for _, name := range []string{"São\u00a0Paulo", "São \u2028\vPaulo", "\ufeffSão\tPaulo\n"} {
		code := municipality.GetCodeByName(municipality.GetCodeByNameParams{MunicipalityName: name, StateCode: "SP"})
		if code == nil || *code != "3550308" {
			t.Errorf("Failing for %q \t Expected: 3550308 | Received: %v", name, code)
		}
	}
}
