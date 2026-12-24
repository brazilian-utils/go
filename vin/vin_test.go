package vin_test

import (
	"testing"

	"github.com/brazilian-utils/go/vin"
)

var isValidTests = []struct {
	input    string
	expected bool
}{
	{"1HGCM82633A004352", true},
	{"1M8GDM9AXKP042788", true},
	{"1m8gdm9axkp042788", true},
	{" 1HGCM82633A004352 ", true},
	{"1HGCM82633A004353", true},
	{"9BWZZZ377VT004251", true},
	{"1HGCM8261UA004352", true},
	{"1HGCM8263IA004352", false},
	{"1HGCM82633A00435", false},
	{"1HGCM8263QA004352", false},
	{"1HGCM8263OA004352", false},
	{"1HGCM8263-A004352", false},
	{"1HGCM826 3A004352", false},
	{"1HGCM8263ſA004352", false},
	{"1HGCM8263ßA00435", false},
	{"00000000000000000", false},
	{"", false},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := vin.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var checkDigitTests = []struct {
	input    string
	expected bool
}{
	{"1HGCM82633A004352", true},
	{"1M8GDM9AXKP042788", true},
	{"1m8gdm9axkp042788", true},
	{"1HGCM82633A004352 ", true},
	{"1HGCM82633A004353", false},
	{"9BWZZZ377VT004251", false},
	{"1HGCM8261UA004352", false},
	{"1HGCM8262ZA004352", false},
	{"1HGCM82690A004352", false},
	{"00000000000000000", false},
	{"", false},
}

func TestIsValidCheckDigit(t *testing.T) {
	for _, table := range checkDigitTests {
		if res := vin.IsValid(table.input, vin.IsValidOptions{CheckDigit: true}); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}
