package cstibscbs_test

import (
	"reflect"
	"testing"

	"github.com/brazilian-utils/go/cstibscbs"
)

var isValidTests = []struct {
	input    interface{}
	expected bool
}{
	{10, true},
	{"000", true},
	{"410", true},
	{"830", true},
	{200, true},
	{0, true},
	{"0", true},
	{"11", true},
	{" 410 ", true},
	{"220", true},
	{"100", false},
	{"999", false},
	{20, false},
	{"060", false},
	{"49", false},
	{"0000", false},
	{"200001", false},
	{"cst200", false},
	{"2.00", false},
	{"200\n1", false},
	{"", false},
	{"   ", false},
	{-200, false},
	{20.5, false},
	{"constructor", false},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := cstibscbs.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %#v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var getTests = []struct {
	input    interface{}
	expected *cstibscbs.CstIbsCbs
}{
	{410, &cstibscbs.CstIbsCbs{Code: "410", Description: "Imunidade e não incidência"}},
	{"000", &cstibscbs.CstIbsCbs{Code: "000", Description: "Tributação integral"}},
	{620, &cstibscbs.CstIbsCbs{Code: "620", Description: "Tributação monofásica"}},
	{"200", &cstibscbs.CstIbsCbs{Code: "200", Description: "Alíquota reduzida"}},
	{"011", &cstibscbs.CstIbsCbs{Code: "011", Description: "Tributação com alíquotas uniformes reduzidas"}},
	{"820", &cstibscbs.CstIbsCbs{Code: "820", Description: "Tributação em documento específico"}},
	{"222", &cstibscbs.CstIbsCbs{Code: "222", Description: "Redução de base de cálculo"}},
	{"515", &cstibscbs.CstIbsCbs{Code: "515", Description: "Diferimento com redução de alíquota"}},
	{"811", &cstibscbs.CstIbsCbs{Code: "811", Description: "Ajustes"}},
	{10, &cstibscbs.CstIbsCbs{Code: "010", Description: "Tributação com alíquotas uniformes"}},
	{"10", &cstibscbs.CstIbsCbs{Code: "010", Description: "Tributação com alíquotas uniformes"}},
	{" 010 ", &cstibscbs.CstIbsCbs{Code: "010", Description: "Tributação com alíquotas uniformes"}},
	{0, &cstibscbs.CstIbsCbs{Code: "000", Description: "Tributação integral"}},
	{"100", nil},
	{"060", nil},
	{"0000", nil},
	{"200001", nil},
	{"cst200", nil},
	{"2-00", nil},
	{"", nil},
	{"__proto__", nil},
	{-200, nil},
	{20.5, nil},
}

func TestGet(t *testing.T) {
	for _, table := range getTests {
		if res := cstibscbs.Get(table.input); !reflect.DeepEqual(res, table.expected) {
			t.Errorf("Failing for %#v \t Expected: %+v | Received: %+v", table.input, table.expected, res)
		}
	}
}
