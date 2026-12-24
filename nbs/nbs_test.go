package nbs_test

import (
	"reflect"
	"testing"

	"github.com/brazilian-utils/go/nbs"
)

var formatTests = []struct {
	input    interface{}
	opts     []nbs.FormatOptions
	expected string
}{
	{-101011100, nil, ""},
	{"101011100", nil, "1.0101.11.00"},
	{126050000, nil, "1.2605.00.00"},
	{"1.0101.11.00", nil, "1.0101.11.00"},
	{"999999999", nil, "9.9999.99.99"},
	{"1", nil, "1"},
	{"10", nil, "1.0"},
	{"10101", nil, "1.0101"},
	{"101011", nil, "1.0101.1"},
	{"1010111", nil, "1.0101.11"},
	{"10101110", nil, "1.0101.11.0"},
	{"abc101011100", nil, "1.0101.11.00"},
	{"1010111009", nil, "1.0101.11.00"},
	{"", nil, ""},
	{"abc", nil, ""},
	{-1, nil, ""},
	{1.5, nil, ""},
	{1e+21, nil, ""},
	{"1", []nbs.FormatOptions{{Pad: true}}, "0.0000.00.01"},
	{"10101", []nbs.FormatOptions{{Pad: true}}, "0.0001.01.01"},
	{"101011100", []nbs.FormatOptions{{Pad: true}}, "1.0101.11.00"},
	{"", []nbs.FormatOptions{{Pad: true}}, ""},
	{"abc", []nbs.FormatOptions{{Pad: true}}, ""},
	{1, []nbs.FormatOptions{{Pad: true}}, "0.0000.00.01"},
	{"10", []nbs.FormatOptions{{Pad: false}}, "1.0"},
	{-1, []nbs.FormatOptions{{Pad: true}}, ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := nbs.Format(table.input, table.opts...); res != table.expected {
			t.Errorf("Failing for %#v %+v \t Expected: %q | Received: %q", table.input, table.opts, table.expected, res)
		}
	}
}

var parseTests = []struct {
	input    interface{}
	expected string
}{
	{"1.0101.11.00", "101011100"},
	{"1?ABC.0101-11/00abc", "101011100"},
	{"1.0101.11.00999", "101011100"},
	{126050000, "126050000"},
	{"1.01", "101"},
	{"1", "1"},
	{"", ""},
	{-1, ""},
	{1.5, ""},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := nbs.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %#v \t Expected: %q | Received: %q", table.input, table.expected, res)
		}
	}
}

var isValidTests = []struct {
	input    interface{}
	expected bool
}{
	{"1.0101", false},
	{"101011100", true},
	{"1.0101.11.00", true},
	{"1.2606.00.00", true},
	{101011100, true},
	{"1.01", false},
	{"1.0101.1", false},
	{"1.9999.99.99", false},
	{"1.0101.11.01", false},
	{"1.0101abc11.00", false},
	{"1..0101.11.00", true},
	{"", false},
	{-101011100, false},
	{"constructor", false},
	{"  1.0101.11.00\n", true},
	{"1.0402.29.00", true},
	{"1.0403.29.00", true},
	{"1.0904.40.00", true},
	{"9.9999.99.99", false},
	{101011100.5, false},
	{"1.0101 - 11/.00", true},
	{"10..101.11.00", false},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := nbs.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %#v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var getTests = []struct {
	input    interface{}
	expected *nbs.Nbs
}{
	{"1.0101.11.00", &nbs.Nbs{Code: "101011100", Description: "Serviços de construção de edificações residenciais de um e dois pavimentos"}},
	{"101011100", &nbs.Nbs{Code: "101011100", Description: "Serviços de construção de edificações residenciais de um e dois pavimentos"}},
	{101011100, &nbs.Nbs{Code: "101011100", Description: "Serviços de construção de edificações residenciais de um e dois pavimentos"}},
	{126050000, &nbs.Nbs{Code: "126050000", Description: "Serviços domésticos"}},
	{"  1.0101.11.00\n", &nbs.Nbs{Code: "101011100", Description: "Serviços de construção de edificações residenciais de um e dois pavimentos"}},
	{"1 0101 11 00", &nbs.Nbs{Code: "101011100", Description: "Serviços de construção de edificações residenciais de um e dois pavimentos"}},
	{"1-0101-11-00", &nbs.Nbs{Code: "101011100", Description: "Serviços de construção de edificações residenciais de um e dois pavimentos"}},
	{"1/0101/11/00", &nbs.Nbs{Code: "101011100", Description: "Serviços de construção de edificações residenciais de um e dois pavimentos"}},
	{"1.010111.00", &nbs.Nbs{Code: "101011100", Description: "Serviços de construção de edificações residenciais de um e dois pavimentos"}},
	{"1.0904.40.00", &nbs.Nbs{Code: "109044000", Description: "Serviços de retrocessão"}},
	{"1.0402.29.00", &nbs.Nbs{Code: "104022900", Description: "Serviços de transporte aquaviário nacional, exceto local, de passageiros não classificados em subposições anteriores"}},
	{"1.0402.11.10", &nbs.Nbs{Code: "104021110", Description: "Serviços de transporte rodoviário nacional, exceto local, prestados exclusivamente por meio de ônibus"}},
	{"1.0402.11.11", nil},
	{"1.1706.24.00", &nbs.Nbs{Code: "117062400", Description: "Serviços de distribuição de programas de televisão por assinatura, na modalidade \"pague por exibição\" (pay-per-view)"}},
	{"1.01", nil},
	{"1.0101", nil},
	{"1.0101.1", nil},
	{"1.9999.99.99", nil},
	{"9.9999.99.99", nil},
	{"1..0101.11.00", &nbs.Nbs{Code: "101011100", Description: "Serviços de construção de edificações residenciais de um e dois pavimentos"}},
	{"1.0101abc11.00", nil},
	{"10.101.11.00", nil},
	{"1010111000", nil},
	{"1,0101,11,00", nil},
	{"", nil},
	{-101011100, nil},
	{101011100.5, nil},
	{"1.0101 - 11/.00", &nbs.Nbs{Code: "101011100", Description: "Serviços de construção de edificações residenciais de um e dois pavimentos"}},
}

func TestGet(t *testing.T) {
	for _, table := range getTests {
		if res := nbs.Get(table.input); !reflect.DeepEqual(res, table.expected) {
			t.Errorf("Failing for %#v \t Expected: %+v | Received: %+v", table.input, table.expected, res)
		}
	}
}
