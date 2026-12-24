package classtrib_test

import (
	"reflect"
	"testing"

	"github.com/brazilian-utils/go/classtrib"
)

var isValidTests = []struct {
	input    interface{}
	opts     []classtrib.IsValidOptions
	expected bool
}{
	{"200001", []classtrib.IsValidOptions{{Cst: "000"}}, false},
	{"220001", nil, false},
	{"000001", nil, true},
	{"200001", nil, true},
	{"410999", nil, true},
	{"830001", nil, true},
	{200001, nil, true},
	{1, nil, true},
	{"11001", nil, true},
	{" 200001 ", nil, true},
	{"221004", nil, true},
	{"220003", nil, false},
	{"999999", nil, false},
	{0, nil, false},
	{"0200001", nil, false},
	{"200", nil, false},
	{"c200001", nil, false},
	{"200 001", nil, false},
	{"", nil, false},
	{-200001, nil, false},
	{200001.5, nil, false},
	{"200001", []classtrib.IsValidOptions{{Cst: "200"}}, true},
	{"410999", []classtrib.IsValidOptions{{Cst: 410}}, true},
	{"620007", []classtrib.IsValidOptions{{Cst: " 620 "}}, true},
	{1, []classtrib.IsValidOptions{{Cst: 0}}, true},
	{"011001", []classtrib.IsValidOptions{{Cst: "11"}}, true},
	{"010001", []classtrib.IsValidOptions{{Cst: "011"}}, false},
	{"220001", []classtrib.IsValidOptions{{Cst: "220"}}, false},
	{"200001", []classtrib.IsValidOptions{{Cst: ""}}, false},
	{"200001", []classtrib.IsValidOptions{{Cst: "200001"}}, false},
	{"200001", []classtrib.IsValidOptions{{Cst: -200}}, false},
	{"200001", []classtrib.IsValidOptions{{}}, true},
	{"999999", []classtrib.IsValidOptions{{}}, false},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := classtrib.IsValid(table.input, table.opts...); res != table.expected {
			t.Errorf("Failing for %#v %+v \t Expected: %v | Received: %v", table.input, table.opts, table.expected, res)
		}
	}
}

var getTests = []struct {
	input    interface{}
	expected *classtrib.ClassTrib
}{
	{"000002", &classtrib.ClassTrib{Code: "000002", Cst: "000", Name: "Exploração de via", Description: "Exploração de via, observado o art. 11 da Lei Complementar nº 214, de 2025."}},
	{"410999", &classtrib.ClassTrib{Code: "410999", Cst: "410", Name: "Operações não onerosas sem previsão de tributação, não especificadas anteriormente", Description: "Operações não onerosas sem previsão de tributação, não especificadas anteriormente, observado o art. 4º da Lei Complementar nº 214, de 2025."}},
	{811001, &classtrib.ClassTrib{Code: "811001", Cst: "811", Name: "Anulação de Crédito por Saídas Imunes/Isentas", Description: "Anulação de crédito proporcional ao valor das operações imunes e isentas, observado o art. 51 da Lei Complementar nº 214, de 2025."}},
	{1, &classtrib.ClassTrib{Code: "000001", Cst: "000", Name: "Situações tributadas integralmente pelo IBS e CBS.", Description: "Situações tributadas integralmente pelo IBS e CBS."}},
	{"1", &classtrib.ClassTrib{Code: "000001", Cst: "000", Name: "Situações tributadas integralmente pelo IBS e CBS.", Description: "Situações tributadas integralmente pelo IBS e CBS."}},
	{" 000001 ", &classtrib.ClassTrib{Code: "000001", Cst: "000", Name: "Situações tributadas integralmente pelo IBS e CBS.", Description: "Situações tributadas integralmente pelo IBS e CBS."}},
	{10002, &classtrib.ClassTrib{Code: "010002", Cst: "010", Name: "Operações do serviço financeiro", Description: "Operações do serviço financeiro"}},
	{"620007", &classtrib.ClassTrib{Code: "620007", Cst: "620", Name: "Perecimento, deteriorização, roubo, furto ou extravio no regime monofásico", Description: "Perecimento, deteriorização, roubo, furto ou extravio no regime monofásico sem estorno de crédito, observado o art. 47 da Lei Complementar nº 214, de 2025."}},
	{"830001", &classtrib.ClassTrib{Code: "830001", Cst: "830", Name: "Documento com exclusão da BC da CBS e do IBS de energia elétrica fornecida pela distribuidora à UC", Description: "Documento com exclusão da base de cálculo da CBS e do IBS refrente à energia elétrica fornecida pela distribuidora à unidade consumidora, conforme Art 28, parágrafos 3° e 4°."}},
	{"220001", nil},
	{"220002", nil},
	{"220003", nil},
	{"999999", nil},
	{"000000", nil},
	{"2000010", nil},
	{"200", nil},
	{"c200001", nil},
	{"200.001", nil},
	{"", nil},
	{"__proto__", nil},
	{-200001, nil},
	{200001.5, nil},
}

func TestGet(t *testing.T) {
	for _, table := range getTests {
		if res := classtrib.Get(table.input); !reflect.DeepEqual(res, table.expected) {
			t.Errorf("Failing for %#v \t Expected: %+v | Received: %+v", table.input, table.expected, res)
		}
	}
}
