package bankaccount_test

import (
	"testing"

	"github.com/brazilian-utils/go/bankaccount"
)

func TestIsValidByBankRule(t *testing.T) {
	tests := []struct {
		bank, agency, account, digit string
		expected                     bool
	}{
		{"260", "0001", "5216125", "0", true},
		{"260", "0001", "1699629", "9", true},
		{"260", "0001", "96805203", "6", true},
		{"260", "0001", "00076832060", "9", true},
		{"260", "0001", "5216125", "1", false},
		{"260", "0001", "96805203", "3", false},
		{"260", "001", "5216125", "0", false},
		{"260", "0001", "5216", "0", false},
		{"260", "0001", "5216125", "X", false},
		{"260", "0001", "5216125", "00", false},
		{"399", "0007", "853838", "6", true},
		{"399", "1996", "498991", "4", true},
		{"399", "1913", "104012", "0", true},
		{"399", "0000", "000006", "0", true},
		{"399", "0007", "853838", "7", false},
		{"399", "1996", "498991", "5", false},
		{"399", "0007", "85383", "6", false},
		{"336", "1", "1", "3", true},
		{"336", "00001", "1234567890123", "7", true},
		{"336", "0001", "123456789", "X", false},
		{"336", "0001", "123456789", "12", false},
	}
	for _, table := range tests {
		params := bankaccount.IsValidParams{BankCode: table.bank, Agency: table.agency, Account: table.account, Digit: table.digit}
		if res := bankaccount.IsValid(params); res != table.expected {
			t.Errorf("Failing for %+v \t Expected: %v | Received: %v", params, table.expected, res)
		}
	}
}
