package legalprocess_test

import (
	"testing"
	"time"

	"github.com/brazilian-utils/go/legalprocess"
)

var isValidTests = []struct {
	input    string
	expected bool
}{
	// Valid IDs (DD = 98 - ((N*100) mod 97), per CNJ Res. 65/2008 art. 1º §2º)
	{"00020802520125150049", true},
	{"0000100-85.2008.1.00.0000", true},
	{"0000100-68.2008.4.06.0000", true},
	{"0000100-47.2008.5.90.0000", true},

	// Formatted valid IDs
	{"0002080-25.2012.5.15.0049", true},
	{" 0002080-25.2012.5.15.0049 ", true},
	{"0002080/25 2012.5.15--0049", true},

	// Invalid
	{"123", false},
	{"", false},
	{"12345678901234567890", false}, // valid length but likely bad checksum/orgao
	{"0000000000000000000a", false},
	{"0002080-26.2012.5.15.0049", false},
	{"000208-0252012.5.15.0049", false},
	{"-00020802520125150049", false},
	{"00020802520125150049.", false},
	// Tribunals that do not exist.
	{"68476506120233030000", false},
	{"0000100-58.2008.1.01.0000", false},
	{"0000100-68.2008.4.07.0000", false},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := legalprocess.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var formatTests = []struct {
	input    interface{}
	opts     []legalprocess.FormatOptions
	expected string
}{
	{"12345678901234567890", nil, "1234567-89.0123.4.56.7890"},
	{"98765432109876543210", nil, "9876543-21.0987.6.54.3210"},
	{"0002080-25.2012.5.15.0049", nil, "0002080-25.2012.5.15.0049"},
	{"123", nil, "123"},
	{"12345678", nil, "1234567-8"},
	{"0002080252012", nil, "0002080-25.2012"},
	{"0002080@$25201%!@2515.%0049123123", nil, "0002080-25.2012.5.15.0049"},
	{12345678, nil, "1234567-8"},
	{"20802520125150049", []legalprocess.FormatOptions{{Pad: true}}, "0002080-25.2012.5.15.0049"},
	{int64(20802520125150), []legalprocess.FormatOptions{{Pad: true}}, "0000002-08.0252.0.12.5150"},
	{"", []legalprocess.FormatOptions{{Pad: true}}, ""},
	{"abc", nil, ""},
	{-12345678, nil, ""},
	{1.5, nil, ""},
	{nil, nil, ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := legalprocess.Format(table.input, table.opts...); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestGenerate(t *testing.T) {
	year := time.Now().Year()
	for orgao := 1; orgao <= 9; orgao++ {
		generated := legalprocess.Generate(legalprocess.GenerateOptions{Year: year, Court: orgao})
		if generated == "" {
			t.Errorf("Expected non-empty result for orgao %d", orgao)
			continue
		}
		if len(generated) != 20 {
			t.Errorf("Expected 20 digits for orgao %d, got %d: %v", orgao, len(generated), generated)
			continue
		}
		if !legalprocess.IsValid(generated) {
			t.Errorf("Generated invalid ID for orgao %d: %v", orgao, generated)
		}
	}
}

func TestGenerateYear(t *testing.T) {
	if info := legalprocess.GetInfo(legalprocess.Generate(legalprocess.GenerateOptions{Year: 9999, Court: 9})); info == nil || info.Year != 9999 || info.SegmentCode != "9" {
		t.Errorf("Expected a valid ID of 9999 and segment 9, got %+v", info)
	}
}

func TestGenerateNoOptions(t *testing.T) {
	generated := legalprocess.Generate()
	if len(generated) != 20 {
		t.Errorf("Expected 20 digits, got %d: %v", len(generated), generated)
	}
	if !legalprocess.IsValid(generated) {
		t.Errorf("Generated invalid ID: %v", generated)
	}
}

func TestGenerateInvalidArgs(t *testing.T) {
	if res := legalprocess.Generate(legalprocess.GenerateOptions{Year: 2020, Court: 5}); res != "" {
		t.Errorf("Expected empty for past year, got %v", res)
	}
	for _, opts := range []legalprocess.GenerateOptions{{Court: 10}, {Court: -1}, {Year: 10000}, {Year: 99999}, {Year: -1}, {HasCourt: true}, {HasYear: true}} {
		if res := legalprocess.Generate(opts); res != "" {
			t.Errorf("Expected empty for %+v, got %v", opts, res)
		}
	}
}

func TestRemoveSymbols(t *testing.T) {
	if res := legalprocess.RemoveSymbols("1666923-98.2026.9.26.4931"); res != "16669239820269264931" {
		t.Errorf("Expected 16669239820269264931, got %v", res)
	}
	if res := legalprocess.RemoveSymbols("abc"); res != "abc" {
		t.Errorf("Expected abc, got %v", res)
	}
}

func TestParse(t *testing.T) {
	if res := legalprocess.Parse("0002080-25.2012.5.15.0049"); res != "00020802520125150049" {
		t.Errorf("Expected 00020802520125150049, got %v", res)
	}
	if res := legalprocess.Parse(12345678); res != "12345678" {
		t.Errorf("Expected 12345678, got %v", res)
	}
	if res := legalprocess.Parse(-1); res != "" {
		t.Errorf("Expected empty for a negative number, got %v", res)
	}
	if res := legalprocess.Parse("00020802520125150049123"); res != "00020802520125150049" {
		t.Errorf("Expected truncation to 20 digits, got %v", res)
	}
}
