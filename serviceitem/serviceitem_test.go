package serviceitem_test

import (
	"reflect"
	"testing"

	"github.com/brazilian-utils/go/serviceitem"
)

var isValidTests = []struct {
	input    interface{}
	expected bool
}{
	{"3.01", false},
	{"99.01", false},
	{"1.01", true},
	{"17.25", true},
	{"40.01", true},
	{"01.01", true},
	{"0101", true},
	{101, true},
	{"101", true},
	{"17.07", false},
	{"010101", false},
	{"1.1", false},
	{"1-01", true},
	{"", false},
	{1.01, false},
	{"  1.01\n", true},
	{"constructor", false},
	{"11.05", true},
	{"7.14", false},
	{"7.15", false},
	{"13.01", false},
	{-101, false},
	{"1 01", true},
	{"1..01", true},
	{"1/01", true},
	{"1_01", false},
	{"1,01", false},
	{"1.01.01", false},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := serviceitem.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %#v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var getTests = []struct {
	input    interface{}
	expected *serviceitem.ServiceItem
}{
	{"1.01", &serviceitem.ServiceItem{Code: "1.01", Description: "Análise e desenvolvimento de sistemas."}},
	{"0101", &serviceitem.ServiceItem{Code: "1.01", Description: "Análise e desenvolvimento de sistemas."}},
	{"1.02", &serviceitem.ServiceItem{Code: "1.02", Description: "Programação."}},
	{"01.01", &serviceitem.ServiceItem{Code: "1.01", Description: "Análise e desenvolvimento de sistemas."}},
	{"101", &serviceitem.ServiceItem{Code: "1.01", Description: "Análise e desenvolvimento de sistemas."}},
	{101, &serviceitem.ServiceItem{Code: "1.01", Description: "Análise e desenvolvimento de sistemas."}},
	{"40.01", &serviceitem.ServiceItem{Code: "40.01", Description: "Obras de arte sob encomenda."}},
	{4001, &serviceitem.ServiceItem{Code: "40.01", Description: "Obras de arte sob encomenda."}},
	{"10.04", &serviceitem.ServiceItem{Code: "10.04", Description: "Agenciamento, corretagem ou intermediação de contratos de arrendamento mercantil (leasing), de franquia (franchising) e de faturização (factoring)."}},
	{"11.05", &serviceitem.ServiceItem{Code: "11.05", Description: "Serviços relacionados ao monitoramento e rastreamento a distância, em qualquer via ou local, de veículos, cargas, pessoas e semoventes em circulação ou movimento, realizados por meio de telefonia móvel, transmissão de satélites, rádio ou qualquer outro meio, inclusive pelas empresas de Tecnologia da Informação Veicular, independentemente de o prestador de serviços ser proprietário ou não da infraestrutura de telecomunicações que utiliza."}},
	{" 1.01\n", &serviceitem.ServiceItem{Code: "1.01", Description: "Análise e desenvolvimento de sistemas."}},
	{"17.14", &serviceitem.ServiceItem{Code: "17.14", Description: "Advocacia"}},
	{"3.01", nil},
	{"7.14", nil},
	{"7.15", nil},
	{"13.01", nil},
	{"17.07", nil},
	{"99.01", nil},
	{"1", nil},
	{"010101", nil},
	{"1.01.01", nil},
	{"1.10", nil},
	{"41.01", nil},
	{"1.1", nil},
	{"1-01", &serviceitem.ServiceItem{Code: "1.01", Description: "Análise e desenvolvimento de sistemas."}},
	{"1,01", nil},
	{"001.01", nil},
	{"", nil},
	{1.01, nil},
	{-101, nil},
	{"1 01", &serviceitem.ServiceItem{Code: "1.01", Description: "Análise e desenvolvimento de sistemas."}},
	{"1..01", &serviceitem.ServiceItem{Code: "1.01", Description: "Análise e desenvolvimento de sistemas."}},
	{"1_01", nil},
}

func TestGet(t *testing.T) {
	for _, table := range getTests {
		if res := serviceitem.Get(table.input); !reflect.DeepEqual(res, table.expected) {
			t.Errorf("Failing for %#v \t Expected: %+v | Received: %+v", table.input, table.expected, res)
		}
	}
}
