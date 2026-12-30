package pis_test

import (
	"testing"

	"github.com/brazilian-utils/go/pis"
)

var isValidTests = []struct {
	input    string
	expected bool
}{
	{"12345678900", true},
	{"52555121685", true},

	// Invalid
	{"12345678901", false},
	{"1234567890", false},
	{"123456789012", false},
	{"", false},
	{"8217853746a", false},
	{"123.45678.90-9", false},
	{"00000000000", false}, // repeated digits, even if checksum matches
	{"99999999999", false},
	{"120_56874_10_7", false},
	{"a12056874107", false},

	// Ignored characters, in any position
	{"123.45678.90-0", true},
	{"120.5641.284-7", true},
	{"120/56874/10-7", true},
	{"120 56874 10 7", true},
	{" (120),56874*107\n", true},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := pis.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var formatTests = []struct {
	input    interface{}
	expected string
}{
	{"12345678900", "123.45678.90-0"},
	{"52555121685", "525.55121.68-5"},
	{"invalid", ""},
	{"1234567890", "123.45678.90"},
	{"12345678901", "123.45678.90-1"}, // the check digit is not verified
	{"1234", "123.4"},
	{"0000000000000", "000.00000.00-0"},
	{12345678901, "123.45678.90-1"},
	{-1, ""},
	{1.5, ""},
	{9007199254740992, ""},
	{nil, ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := pis.Format(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var formatOptionsTests = []struct {
	input    interface{}
	opts     pis.FormatOptions
	expected string
}{
	{"1234", pis.FormatOptions{Pad: true}, "000.00001.23-4"},
	{"", pis.FormatOptions{Pad: true}, ""},
	{"12345678901", pis.FormatOptions{Obfuscate: true}, "***.45678.90-*"},
	{1234, pis.FormatOptions{Pad: true, Obfuscate: true}, "***.00001.23-*"},
}

func TestFormatOptions(t *testing.T) {
	for _, table := range formatOptionsTests {
		if res := pis.Format(table.input, table.opts); res != table.expected {
			t.Errorf("Failing for %v %+v \t Expected: %v | Received: %v", table.input, table.opts, table.expected, res)
		}
	}
}

var removeSymbolsTests = []struct {
	input    string
	expected string
}{
	{"55984775363", "55984775363"},
	{"559.84775.36-3", "55984775363"},
	{"", ""},
	{"   ", "   "},
	{"abc", "abc"},
}

func TestRemoveSymbols(t *testing.T) {
	for _, table := range removeSymbolsTests {
		if res := pis.RemoveSymbols(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var parseTests = []struct {
	input    interface{}
	expected string
}{
	{"123.45678.90-1", "12345678901"},
	{"12345678901", "12345678901"},
	{"123#Error*&@#45678#Char!90-1", "12345678901"},
	{"", ""},
	{"12345678901123", "12345678901"},
	{12345678901, "12345678901"},
	{-1, ""},
	{1.5, ""},
	{9007199254740992, ""},
	{nil, ""},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := pis.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestGenerate(t *testing.T) {
	for i := 0; i < 100; i++ {
		generated := pis.Generate()
		if len(generated) != 11 {
			t.Fatalf("Expected 11 digits, got %d: %v", len(generated), generated)
		}
		if !pis.IsValid(generated) {
			t.Fatalf("Generated invalid PIS on iteration %d: %v", i, generated)
		}
	}
}
