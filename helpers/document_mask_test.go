package helpers_test

import (
	"testing"

	"github.com/brazilian-utils/go/helpers"
)

func TestDigitGroupsRegexp(t *testing.T) {
	regex := helpers.DigitGroupsRegexp(2, 3)
	tests := []struct {
		input    string
		expected bool
	}{
		{"12345", true},
		{"12.345", true},
		{"12 .-/\u00a0\ufeff345", true},
		{" \t\v12345\n\u2028", true},
		{"123.45", false},
		{"1234", false},
		{"123456", false},
		{"12_345", false},
		{".12345", false},
		{"12345-", false},
		{"", false},
	}
	for _, table := range tests {
		if res := regex.MatchString(table.input); res != table.expected {
			t.Errorf("Failing for %q \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestRemoveSeparators(t *testing.T) {
	tests := []struct{ input, expected string }{
		{" 12.34-5/6\ufeff\n", "123456"},
		{"1_2,3a", "1_2,3a"},
		{"", ""},
	}
	for _, table := range tests {
		if res := helpers.RemoveSeparators(table.input); res != table.expected {
			t.Errorf("Failing for %q \t Expected: %q | Received: %q", table.input, table.expected, res)
		}
	}
}

func TestIsRepeated(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"111", true},
		{"1", true},
		{"112", false},
		{"", false},
	}
	for _, table := range tests {
		if res := helpers.IsRepeated(table.input); res != table.expected {
			t.Errorf("Failing for %q \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestObfuscate(t *testing.T) {
	tests := []struct{ input, expected string }{
		{"12.345-6", "**.345-*"},
		{"12.3", "**.3"},
		{"1", "*"},
		{"", ""},
	}
	for _, table := range tests {
		if res := helpers.Obfuscate(table.input, "**.000-*"); res != table.expected {
			t.Errorf("Failing for %q \t Expected: %q | Received: %q", table.input, table.expected, res)
		}
	}
}
