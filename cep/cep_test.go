package cep_test

import (
	"testing"

	"github.com/brazilian-utils/go/cep"
)

var isValidTests = []struct {
	input    interface{}
	expected bool
}{
	{"01001000", true},
	{"12345678", true},
	{"00000000", true},
	{"99999999", true},
	{"1234567", false},
	{"123456789", false},
	{"1234567a", false},
	{"abcdefgh", false},
	{"", false},
	{"01001-000", true},
	{"01.001-000", true},
	{" 01001-000 ", true},
	{"013 10 100", true},
	{"0131/0100", true},
	{"--0131 0100", true},
	{"01001_000", false},
	{"CEP 01001-000", false},
	{20040020, true},
	{1001000, false}, // a number does not get its leading zero back
	{-20040020, false},
	{2004002.1, false},
	{nil, false},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := cep.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var formatTests = []struct {
	input    interface{}
	expected string
}{
	{"01001000", "01001-000"},
	{"12345678", "12345-678"},
	{"99999999", "99999-999"},
	{"01001-000", "01001-000"},
	{"0", "0"},
	{"01001", "01001"},
	{"010010", "01001-0"},
	{"1234567", "12345-67"},
	{"123456789", "12345-678"},
	{"abcdefgh", ""},
	{"", ""},
	{20040020, "20040-020"},
	{1001000, "10010-00"},
	{-20040020, ""},
	{1.5, ""},
	{nil, ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := cep.Format(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var formatPadTests = []struct {
	input    interface{}
	expected string
}{
	{1001000, "01001-000"},
	{"1", "00000-001"},
	{"01001000", "01001-000"},
	{"", ""},
	{"abc", ""},
}

func TestFormatPad(t *testing.T) {
	for _, table := range formatPadTests {
		if res := cep.Format(table.input, cep.FormatOptions{Pad: true}); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var removeSymbolsTests = []struct {
	input    string
	expected string
}{
	{"91906292", "91906292"},
	{"91906-292", "91906292"},
	{"", ""},
	{"   ", "   "},
	{"abc", "abc"},
}

func TestRemoveSymbols(t *testing.T) {
	for _, table := range removeSymbolsTests {
		if res := cep.RemoveSymbols(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var parseTests = []struct {
	input    interface{}
	expected string
}{
	{"01001-000", "01001000"},
	{"01001000", "01001000"},
	{"a0.10cr01?00#ab0", "01001000"},
	{"", ""},
	{"01001000123", "01001000"},
	{20040020, "20040020"},
	{-20040020, ""},
	{1.5, ""},
	{nil, ""},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := cep.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestGenerate(t *testing.T) {
	for i := 0; i < 1000; i++ {
		generated := cep.Generate()
		if len(generated) != 8 {
			t.Errorf("Expected generated CEP to have 8 characters, got %q", generated)
		}
		if cep.GetState(generated) == nil {
			t.Errorf("Expected generated CEP to be in the range of a state, got %v", generated)
		}
	}
}
