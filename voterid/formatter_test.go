package voterid_test

import (
	"testing"

	"github.com/brazilian-utils/go/voterid"
)

var formatTests = []struct {
	input    interface{}
	expected string
}{
	// Valid voter IDs
	{"690847092828", "6908 4709 28 28"},
	{"163204010922", "1632 0401 09 22"},
	{"217633460930", "2176 3346 09 30"},
	{"858224120973", "8582 2412 09 73"},
	{"149426030183", "1494 2603 01 83"},

	// Already formatted
	{"6908 4709 28 28", "6908 4709 28 28"},

	// The check digits are not verified
	{"690847092827", "6908 4709 28 27"},

	// Partial voter IDs
	{"1", "1"},
	{"12345", "1234 5"},
	{"123456780", "1234 5678 0"},

	// No digits
	{"", ""},
	{"abcdefghijkl", ""},

	// Digits after the 12th are dropped
	{"3244567800167", "3244 5678 00 16"},
	{"7865793030175", "7865 7930 30 17"},

	{690847092828, "6908 4709 28 28"},
	{-1, ""},
	{1.5, ""},
	{9007199254740992, ""},
	{nil, ""},
}

func TestFormat(t *testing.T) {
	for _, test := range formatTests {
		result := voterid.Format(test.input)
		if result != test.expected {
			t.Errorf("Format(%q) = %q, expected %q", test.input, result, test.expected)
		}
	}
}

var formatOptionsTests = []struct {
	input    interface{}
	opts     voterid.FormatOptions
	expected string
}{
	{"123450159", voterid.FormatOptions{Pad: true}, "0001 2345 01 59"},
	{"", voterid.FormatOptions{Pad: true}, ""},
	{"123456780175", voterid.FormatOptions{Obfuscate: true}, "***4 5678 01 **"},
	{"12", voterid.FormatOptions{Obfuscate: true}, "**"},
	{123450159, voterid.FormatOptions{Pad: true, Obfuscate: true}, "***1 2345 01 **"},
}

func TestFormatOptions(t *testing.T) {
	for _, table := range formatOptionsTests {
		if res := voterid.Format(table.input, table.opts); res != table.expected {
			t.Errorf("Failing for %v %+v \t Expected: %v | Received: %v", table.input, table.opts, table.expected, res)
		}
	}
}

var parseTests = []struct {
	input    interface{}
	expected string
}{
	{"1234 5678 01 24", "123456780124"},
	{"123456780124", "123456780124"},
	{"", ""},
	{"1234 5678 8 01 91", "123456788019"}, // capped to 12 digits
	{123456780124, "123456780124"},
	{-1, ""},
	{1.5, ""},
	{9007199254740992, ""},
	{nil, ""},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := voterid.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestRemoveSymbols(t *testing.T) {
	if res := voterid.RemoveSymbols("6908 4709 28 28"); res != "690847092828" {
		t.Errorf("Expected 690847092828, got %v", res)
	}
	if res := voterid.RemoveSymbols("abc"); res != "abc" {
		t.Errorf("Expected abc, got %v", res)
	}
}

func BenchmarkFormat(b *testing.B) {
	for i := 0; i < b.N; i++ {
		voterid.Format("690847092828")
	}
}
