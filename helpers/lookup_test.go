package helpers

import "testing"

func TestLookupString(t *testing.T) {
	tests := []struct {
		input    interface{}
		expected string
		ok       bool
	}{
		{"12-3", "12-3", true},
		{"", "", true},
		{0, "0", true},
		{int64(123), "123", true},
		{uint8(7), "7", true},
		{int64(MaxSafeInteger), "9007199254740991", true},
		{int64(MaxSafeInteger) + 1, "", false},
		{uint64(MaxSafeInteger) + 1, "", false},
		{-1, "", false},
		{1.5, "", false},
		{nil, "", false},
		{true, "", false},
	}
	for _, table := range tests {
		res, ok := LookupString(table.input)
		if res != table.expected || ok != table.ok {
			t.Errorf("Failing for %v \t Expected: %q, %v | Received: %q, %v", table.input, table.expected, table.ok, res, ok)
		}
	}
}

func TestPadLookupCode(t *testing.T) {
	tests := []struct {
		input    interface{}
		expected string
		ok       bool
	}{
		{7, "007", true},
		{" 7 ", "007", true},
		{"1234", "1234", true},
		{"1-2", "1-2", true},
		{"", "", true},
		{-7, "", false},
	}
	for _, table := range tests {
		res, ok := PadLookupCode(table.input, 3)
		if res != table.expected || ok != table.ok {
			t.Errorf("Failing for %v \t Expected: %q, %v | Received: %q, %v", table.input, table.expected, table.ok, res, ok)
		}
	}
}

func TestParseDigits(t *testing.T) {
	tests := []struct {
		input    interface{}
		expected string
	}{
		{"1a2b3c4", "123"},
		{12, "12"},
		{"", ""},
		{-12, ""},
	}
	for _, table := range tests {
		if res := ParseDigits(table.input, 3); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %q | Received: %q", table.input, table.expected, res)
		}
	}
}

func TestOnlyAlphanumeric(t *testing.T) {
	if res := OnlyAlphanumeric(" a1-Bç/2 "); res != "A1B2" {
		t.Errorf("Expected: A1B2 | Received: %q", res)
	}
}

func TestMask(t *testing.T) {
	tests := []struct {
		value    string
		pad      bool
		expected string
	}{
		{"", false, ""},
		{"", true, ""},
		{"12", false, "12"},
		{"123", false, "12.3"},
		{"1234", false, "12.34"},
		{"12345", false, "12.34"},
		{"5", true, "00.05"},
	}
	for _, table := range tests {
		if res := Mask(table.value, "00.00", table.pad); res != table.expected {
			t.Errorf("Failing for %q, %v \t Expected: %q | Received: %q", table.value, table.pad, table.expected, res)
		}
	}
	if res := MaskDigits(1234, "00.00", false); res != "12.34" {
		t.Errorf("Expected: 12.34 | Received: %q", res)
	}
	if res := MaskDigits(-1234, "00.00", false); res != "" {
		t.Errorf("Expected an empty string | Received: %q", res)
	}
}
