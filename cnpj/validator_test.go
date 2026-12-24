package cnpj_test

import (
	"testing"

	"github.com/brazilian-utils/go/cnpj"
)

var tables = []struct {
	input    string
	expected bool
}{
	{"000111", false},
	{"00000000000000", false},
	{"11111111111111", false},
	{"22222222222222", false},
	{"33333333333333", false},
	{"44444444444444", false},
	{"55555555555555", false},
	{"66666666666666", false},
	{"77777777777777", false},
	{"88888888888888", false},
	{"99999999999999", false},
	{"13723705000189", true},
	{"60.391.947/0001-00", true},

	// Formatted all-zero sequence: the blacklist used to be checked against
	// the raw (formatted) input, which never matched, letting this slip past
	// even though it mathematically satisfies the checksum.
	{"00.000.000/0000-00", false},

	// Separators only between the groups of the mask, and whitespace around
	{" 60 391.947--000100\n", true},
	{"603.91947/0001-00", false},
	{"60.391.947/0001-00.", false},
	{"6ad0.t391.9asd47/0ad001-00", false},
	{"!13723705000189", false},
	{"13723705000189!", false},
	{"12.ABC.345/01DE-35", false},
}

func TestValidate(t *testing.T) {
	for _, table := range tables {
		if res := cnpj.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestValidateVersion2(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"12.ABC.345/01DE-35", true},
		{"12.abc.345/01de-35", true},
		{"12ABC34501DE35", true},
		{"13723705000189", true},
		{"12.ABC.345/01DE-34", false},
		{"12.ABC.345/01DE-3A", false},
		{"12.ABC.345/01DE-35!", false},
		{"12A.BC345/01DE-35", false},
		{"00000000000000", false},
		{"", false},
	}
	for _, table := range tests {
		if res := cnpj.IsValid(table.input, cnpj.IsValidOptions{Version: 2}); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}
