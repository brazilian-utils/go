package cpf_test

import (
	"testing"

	"github.com/brazilian-utils/go/cpf"
)

var formatTestValues = []struct {
	input    interface{}
	expected string
}{
	{"", ""},
	{"9", "9"},
	{"94", "94"},
	{"943", "943"},
	{"9438", "943.8"},
	{"94389", "943.89"},
	{"943895", "943.895"},
	{"9438957", "943.895.7"},
	{"94389575", "943.895.75"},
	{"943895751", "943.895.751"},
	{"9438957510", "943.895.751-0"},
	{"94389575104", "943.895.751-04"},
	{"94389575104000000", "943.895.751-04"},
	{"943.?ABC895.751-04abc", "943.895.751-04"},
	{94389575104, "943.895.751-04"},
	{-1, ""},
	{1.5, ""},
	{9007199254740992, ""},
	{nil, ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTestValues {
		if res := cpf.Format(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var formatOptionsTests = []struct {
	input    interface{}
	opts     cpf.FormatOptions
	expected string
}{
	{"943895", cpf.FormatOptions{Pad: true}, "000.009.438-95"},
	{"", cpf.FormatOptions{Pad: true}, ""},
	{"94389575104", cpf.FormatOptions{Obfuscate: true}, "***.895.751-**"},
	{"9438", cpf.FormatOptions{Obfuscate: true}, "***.8"},
	{12345678909, cpf.FormatOptions{Obfuscate: true}, "***.456.789-**"},
	{943895, cpf.FormatOptions{Pad: true, Obfuscate: true}, "***.009.438-**"},
}

func TestFormatOptions(t *testing.T) {
	for _, table := range formatOptionsTests {
		if res := cpf.Format(table.input, table.opts); res != table.expected {
			t.Errorf("Failing for %v %+v \t Expected: %v | Received: %v", table.input, table.opts, table.expected, res)
		}
	}
}

var removeSymbolsTests = []struct {
	input    string
	expected string
}{
	{"83159562131", "83159562131"},
	{"831.595.621-31", "83159562131"},
	{"", ""},
	{"   ", "   "},
	{"abc", "abc"},
}

func TestRemoveSymbols(t *testing.T) {
	for _, table := range removeSymbolsTests {
		if res := cpf.RemoveSymbols(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var parseTests = []struct {
	input    interface{}
	expected string
}{
	{"943.895.751-04", "94389575104"},
	{"94389575104", "94389575104"},
	{"943.?ABC895.751-04abc", "94389575104"},
	{"", ""},
	{"94389575104123", "94389575104"},
	{94389575104, "94389575104"},
	{-1, ""},
	{1.5, ""},
	{9007199254740992, ""},
	{nil, ""},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := cpf.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}
