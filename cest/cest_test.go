package cest_test

import (
	"reflect"
	"testing"

	"github.com/brazilian-utils/go/cest"
)

var formatTests = []struct {
	input    interface{}
	opts     []cest.FormatOptions
	expected string
}{
	{"01001", nil, "01.001"},
	{-2899900, nil, ""},
	{"0100100", nil, "01.001.00"},
	{2899900, nil, "28.999.00"},
	{"17.024.05", nil, "17.024.05"},
	{"0", nil, "0"},
	{"01", nil, "01"},
	{"010", nil, "01.0"},
	{"010010", nil, "01.001.0"},
	{100100, nil, "10.010.0"},
	{"0000000", nil, "00.000.00"},
	{"01001009999", nil, "01.001.00"},
	{"", []cest.FormatOptions{{Pad: true}}, ""},
	{"1", []cest.FormatOptions{{Pad: true}}, "00.000.01"},
	{"100100", []cest.FormatOptions{{Pad: true}}, "01.001.00"},
	{"2899900", []cest.FormatOptions{{Pad: true}}, "28.999.00"},
	{100100, []cest.FormatOptions{{Pad: true}}, "01.001.00"},
	{"01001", []cest.FormatOptions{{Pad: false}}, "01.001"},
	{"", nil, ""},
	{"abc0100100", nil, "01.001.00"},
	{"01-001/00", nil, "01.001.00"},
	{289990.1, nil, ""},
	{9007199254740992, nil, ""},
	{-2899900, []cest.FormatOptions{{Pad: true}}, ""},
	{nil, nil, ""},
	{nil, []cest.FormatOptions{{Pad: true}}, ""},
	{"abc", []cest.FormatOptions{{Pad: true}}, ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := cest.Format(table.input, table.opts...); res != table.expected {
			t.Errorf("Failing for %#v %+v \t Expected: %q | Received: %q", table.input, table.opts, table.expected, res)
		}
	}
}

var parseTests = []struct {
	input    interface{}
	expected string
}{
	{"01.001.00", "0100100"},
	{"CEST 28-999/00 ", "2899900"},
	{"01001009876", "0100100"},
	{2899900, "2899900"},
	{100100, "100100"},
	{"28.999", "28999"},
	{"", ""},
	{28999.00001, ""},
	{-1, ""},
	{9007199254740992, ""},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := cest.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %#v \t Expected: %q | Received: %q", table.input, table.expected, res)
		}
	}
}

var isValidTests = []struct {
	input    interface{}
	expected bool
}{
	{"01.001.00", true},
	{100100, true},
	{"03.001.00", false},
	{"01.110.00", false},
	{"03.002.00", false},
	{"03.004.00", false},
	{"03.010.03", false},
	{"03.014.00", false},
	{"03.016.00", false},
	{"10.023.00", false},
	{"17.049.08", false},
	{"17.049.09", false},
	{"20.035.01", false},
	{"27.001.00", false},
	{"0100100", true},
	{"28.999.00", true},
	{"100100", true},
	{"03.021.00", true},
	{"03.021.06", true},
	{"03.021.07", false},
	{"0000000", false},
	{"9999999", false},
	{"", false},
	{"abc0100100", false},
	{"01.001.00.", false},
	{"1.001.00", false},
	{-100100, false},
	{10010.5, false},
	{"       ", false},
	{"05..001.00", true},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := cest.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %#v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var getTests = []struct {
	input    interface{}
	expected *cest.Cest
}{
	{"05.001.00", &cest.Cest{Code: "0500100", Description: "Cimento", Segment: "Cimentos"}},
	{"0500100", &cest.Cest{Code: "0500100", Description: "Cimento", Segment: "Cimentos"}},
	{"01.001.00", &cest.Cest{Code: "0100100", Description: "Catalisadores em colmeia cerâmica ou metálica para conversão catalítica de gases de escape de veículos e outros catalisadores", Segment: "Autopeças"}},
	{500100, &cest.Cest{Code: "0500100", Description: "Cimento", Segment: "Cimentos"}},
	{"500100", &cest.Cest{Code: "0500100", Description: "Cimento", Segment: "Cimentos"}},
	{2899900, &cest.Cest{Code: "2899900", Description: "Outros produtos comercializados pelo sistema de marketing direto porta-a-porta a consumidor final não relacionados em outros itens deste anexo", Segment: "Venda de mercadorias pelo sistema porta a porta"}},
	{"21.046.01", &cest.Cest{Code: "2104601", Description: "Fogões de cozinha, exceto os portáteis", Segment: "Produtos eletrônicos, eletroeletrônicos e eletrodomésticos"}},
	{"5.001.00", nil},
	{" 05.001.00 ", &cest.Cest{Code: "0500100", Description: "Cimento", Segment: "Cimentos"}},
	{"\t05 001-00\n", &cest.Cest{Code: "0500100", Description: "Cimento", Segment: "Cimentos"}},
	{"05/00100", &cest.Cest{Code: "0500100", Description: "Cimento", Segment: "Cimentos"}},
	{"16.001.00", &cest.Cest{Code: "1600100", Description: "Pneus novos, dos tipos utilizados em automóveis de passageiros (incluídos os veículos de uso misto - camionetas e os automóveis de corrida)", Segment: "Pneumáticos, câmaras de ar e protetores de borracha"}},
	{"09.004.00", &cest.Cest{Code: "0900400", Description: "“Starter”", Segment: "Lâmpadas, reatores e “starter”"}},
	{"03.001.00", nil},
	{"17.049.08", nil},
	{"20.035.01", nil},
	{"0000000", nil},
	{"15.001.00", nil},
	{"18.001.00", nil},
	{"05001000", nil},
	{50010000, nil},
	{"", nil},
	{"abc0500100", nil},
	{"05..001.00", &cest.Cest{Code: "0500100", Description: "Cimento", Segment: "Cimentos"}},
	{"050.01.00", nil},
	{-500100, nil},
	{50010.5, nil},
	{9007199254740992, nil},
}

func TestGet(t *testing.T) {
	for _, table := range getTests {
		if res := cest.Get(table.input); !reflect.DeepEqual(res, table.expected) {
			t.Errorf("Failing for %#v \t Expected: %+v | Received: %+v", table.input, table.expected, res)
		}
	}
}
