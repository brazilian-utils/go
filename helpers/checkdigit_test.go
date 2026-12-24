package helpers

import "testing"

func TestGS1CheckDigit(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"789000000001", 7},
		{"7891234", 2},
		{"978853330227", 3},
	}
	for _, table := range tests {
		if res := GS1CheckDigit(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestMod11CheckDigit(t *testing.T) {
	tests := []struct {
		input    string
		expected int
	}{
		{"35260712ABC34501DE3555001000000123110203040", 3},
		{"0", 0},
		{"6", 0},
		{"1", 9},
	}
	for _, table := range tests {
		if res := Mod11CheckDigit(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}
