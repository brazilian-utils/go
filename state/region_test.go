package state_test

import (
	"reflect"
	"testing"

	"github.com/brazilian-utils/go/state"
)

var getCapitalTests = []struct {
	input    string
	expected *state.Capital
}{
	{"SP", &state.Capital{Code: "3550308", Name: "São Paulo", StateCode: "SP"}},
	{"to", &state.Capital{Code: "1721000", Name: "Palmas", StateCode: "TO"}},
	{"ZZ", nil},
	{"TO", &state.Capital{Code: "1721000", Name: "Palmas", StateCode: "TO"}},
	{"RR", &state.Capital{Code: "1400100", Name: "Boa Vista", StateCode: "RR"}},
	{"DF", &state.Capital{Code: "5300108", Name: "Brasília", StateCode: "DF"}},
	{" mg ", &state.Capital{Code: "3106200", Name: "Belo Horizonte", StateCode: "MG"}},
	{"rj", &state.Capital{Code: "3304557", Name: "Rio de Janeiro", StateCode: "RJ"}},
	{"PE", &state.Capital{Code: "2611606", Name: "Recife", StateCode: "PE"}},
	{"", nil},
	{"   ", nil},
	{"__proto__", nil},
	{"S P", nil},
	{"SPX", nil},
}

func TestGetCapital(t *testing.T) {
	for _, table := range getCapitalTests {
		if res := state.GetCapital(table.input); !reflect.DeepEqual(res, table.expected) {
			t.Errorf("Failing for %q \t Expected: %+v | Received: %+v", table.input, table.expected, res)
		}
	}
}

func TestGetRegions(t *testing.T) {
	expected := []state.Region{
		{Code: "N", Name: "Norte", IBGECode: 1},
		{Code: "NE", Name: "Nordeste", IBGECode: 2},
		{Code: "SE", Name: "Sudeste", IBGECode: 3},
		{Code: "S", Name: "Sul", IBGECode: 4},
		{Code: "CO", Name: "Centro-Oeste", IBGECode: 5},
	}
	if res := state.GetRegions(); !reflect.DeepEqual(res, expected) {
		t.Errorf("Expected: %+v | Received: %+v", expected, res)
	}
}

// listByRegionTests has the codes of the entries, in order.
var listByRegionTests = []struct {
	input    string
	expected []string
}{
	{"co", []string{"DF", "GO", "MT", "MS"}},
	{"X", []string{}},
	{"N", []string{"AC", "AP", "AM", "PA", "RO", "RR", "TO"}},
	{"NE", []string{"AL", "BA", "CE", "MA", "PB", "PE", "PI", "RN", "SE"}},
	{"SE", []string{"ES", "MG", "RJ", "SP"}},
	{"S", []string{"PR", "RS", "SC"}},
	{"CO", []string{"DF", "GO", "MT", "MS"}},
	{" co ", []string{"DF", "GO", "MT", "MS"}},
	{"s", []string{"PR", "RS", "SC"}},
	{"", []string{}},
	{"Norte", []string{}},
	{"C O", []string{}},
	{"constructor", []string{}},
}

func TestListByRegion(t *testing.T) {
	for _, table := range listByRegionTests {
		res := []string{}
		for _, e := range state.ListByRegion(table.input) {
			res = append(res, e.Code)
		}
		if !reflect.DeepEqual(res, table.expected) {
			t.Errorf("Failing for %#v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}
