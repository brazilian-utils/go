package bankaccount_test

import (
	"testing"

	"github.com/brazilian-utils/go/bankaccount"
)

func TestIsValidRejectsUnknownBank(t *testing.T) {
	if bankaccount.IsValid(bankaccount.IsValidParams{
		BankCode: "999", Agency: "1234", Account: "123456", Digit: "5",
	}) {
		t.Error("Expected false for an unknown bank code")
	}
}

func TestIsValidRejectsMalformedFields(t *testing.T) {
	tests := []bankaccount.IsValidParams{
		{BankCode: "001", Agency: "", Account: "123456", Digit: "5"},
		{BankCode: "001", Agency: "1234", Account: "", Digit: "5"},
		{BankCode: "001", Agency: "1234", Account: "123456", Digit: ""},
		{BankCode: "001", Agency: "abcd", Account: "123456", Digit: "5"},
	}
	for _, table := range tests {
		if bankaccount.IsValid(table) {
			t.Errorf("Expected false for %+v", table)
		}
	}
}

func TestIsValidGenericFallback(t *testing.T) {
	tests := []struct {
		account, digit string
		expected       bool
	}{
		{"123456", "6", true}, // mod 10
		{"123456", "0", true}, // mod 11, remainder 0
		{"123456", "1", true}, // mod 11, remainder 0 written as 1
		{"123456", "5", false},
		{"123456", "X", false},
		{"123456", "", false},
		{"123456", "123", false},
		{"123.456-78", "2", true},
	}
	for _, table := range tests {
		params := bankaccount.IsValidParams{BankCode: "246", Agency: "123-4", Account: table.account, Digit: table.digit}
		if res := bankaccount.IsValid(params); res != table.expected {
			t.Errorf("Failing for %+v \t Expected: %v | Received: %v", params, table.expected, res)
		}
	}
}
