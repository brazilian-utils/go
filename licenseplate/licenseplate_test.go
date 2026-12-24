package licenseplate_test

import (
	"regexp"
	"testing"

	"github.com/brazilian-utils/go/licenseplate"
)

var isValidTests = []struct {
	input    string
	expected bool
}{
	// Old format
	{"ABC1234", true},
	{"abc1234", true},

	// Mercosul
	{"ABC1D23", true},
	{"abc1d23", true},

	// Masked (hyphen/space tolerated per contract)
	{"ABC-1234", true},
	{"ABC 1234", true},
	{"ABC.1234", true},
	{"ABC/1234", true},
	{"ABC - 1D23", true},
	{" ABC-1234 ", true},
	{"A-BC1234", false},
	{"AB-C1234", false},
	{"ABC12-34", false},
	{"-ABC1234", false},
	{"ABC1234!", false},
	{"A@BC1234", false},
	{"ABC12D3", false},

	// Invalid
	{"ABCD123", false},
	{"AB12345", false},
	{"ABC123", false},
	{"ABC12345", false},
	{"", false},
	{"   ", false},
	{"abc", false},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := licenseplate.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var formatTests = []struct {
	input    string
	expected string
}{
	{"ABC1234", "ABC-1234"},
	{"abc1234", "ABC-1234"},
	{"abc1e34", "ABC1E34"},
	{"ABC1E34", "ABC1E34"},
	{"", ""},
	{"a", "A"},
	{"abc", "ABC"},
	{"abc1", "ABC-1"},
	{"abc123", "ABC-123"},
	{"abc1d", "ABC1D"},
	{"abc1d2", "ABC1D2"},
	{"A-BC 12.34", "ABC-1234"},
	{"ABC12345", "ABC-1234"},
	{"ABCD123", ""},
	{"1234567", ""},
	{"abc12d3", ""},
	{"abc1da2", ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := licenseplate.Format(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var getFormatTests = []struct {
	input    string
	expected string
}{
	{"ABC1234", "LLLNNNN"},
	{"abc1234", "LLLNNNN"},
	{"ABC1D23", "LLLNLNN"},
	{"abc1d23", "LLLNLNN"},
	{"ABCD123", ""},
	{"abc.1d23", "LLLNLNN"},
	{"A-BC1234", ""},
	{"ABC12D3", ""},
	{"ABC1234EXTRA", ""},
}

func TestGetFormat(t *testing.T) {
	for _, table := range getFormatTests {
		if res := licenseplate.GetFormat(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var convertTests = []struct {
	input    string
	expected string
}{
	{"ABC4567", "ABC4F67"},
	{"ABC4067", "ABC4A67"},
	{"ABC4967", "ABC4J67"},
	{"abc1234", "ABC1C34"},
	{"ABC1234", "ABC1C34"},
	{"ABC0000", "ABC0A00"},
	{"ABC9999", "ABC9J99"},
	{"ABC-1234", "ABC1C34"},
	{" abc/1234 ", "ABC1C34"},
	{"A-BC1234", ""},
	{"ABC1D23", ""}, // already Mercosul, not old format
	{"invalid", ""},
	{"", ""},
}

func TestConvertToMercosul(t *testing.T) {
	for _, table := range convertTests {
		if res := licenseplate.ConvertToMercosul(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var removeSymbolsTests = []struct {
	input    string
	expected string
}{
	{"WDG1S21", "WDG1S21"},
	{"wdg1s21", "wdg1s21"},
	{"", ""},
	{"   ", "   "},
	{"abc", "abc"},
}

func TestRemoveSymbols(t *testing.T) {
	for _, table := range removeSymbolsTests {
		if res := licenseplate.RemoveSymbols(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var parseTests = []struct {
	input    string
	expected string
}{
	{"abc-1234", "ABC1234"},
	{"abc1d23", "ABC1D23"},
	{"", ""},
	{"abc123456", "ABC1234"},
	{"A.B/C 1é2@34", "ABC1234"},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := licenseplate.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var isValidFormatTests = []struct {
	input    string
	format   string
	expected bool
}{
	{"ABC1D23", "LLLNLNN", true},
	{"abc1d23", "LLLNLNN", true},
	{"ABC1D23", "LLLNNNN", false},
	{"ABC-1234", "LLLNNNN", true},
	{"ABC1234", "LLLNLNN", false},
	{"ABC1D23", "mercosul", true},
	{"ABC1234", "", true},
	{"abc", "LLLNNNN", false},
	{"abc", "mercosul", false},
}

func TestIsValidFormat(t *testing.T) {
	for _, table := range isValidFormatTests {
		if res := licenseplate.IsValid(table.input, licenseplate.IsValidOptions{Format: table.format}); res != table.expected {
			t.Errorf("Failing for %v %v \t Expected: %v | Received: %v", table.input, table.format, table.expected, res)
		}
	}
}

func TestGenerate(t *testing.T) {
	mercosul := regexp.MustCompile(`^[A-Z]{3}[0-9][K-Z][0-9]{2}$`)
	old := regexp.MustCompile(`^[A-Z]{3}[0-9]{4}$`)
	for i := 0; i < 200; i++ {
		for _, plate := range []string{
			licenseplate.Generate(),
			licenseplate.Generate("LLLNLNN"),
			licenseplate.Generate("invalid"),
			licenseplate.Generate("lllnnnn"),
		} {
			if !mercosul.MatchString(plate) {
				t.Errorf("Generated invalid Mercosul plate: %v", plate)
			}
		}
		if plate := licenseplate.Generate("LLLNNNN"); !old.MatchString(plate) {
			t.Errorf("Generated invalid old format plate: %v", plate)
		}
	}
}
