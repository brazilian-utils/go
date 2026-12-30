package email_test

import (
	"strings"
	"testing"

	"github.com/brazilian-utils/go/email"
)

var tables = []struct {
	input    string
	expected bool
}{
	{"brutils@brutils.com", true},
	{"user@example.org", true},
	{"user.name@domain.com", true},
	{"user+tag@domain.co.uk", true},
	{"user-name@domain.com", true},
	{"user_name@domain.com", true},
	{"a@b.co", true},
	{"o'brien@example.com", true},
	{"USER@EXAMPLE.COM", true},
	{"user@example.xn--p1ai", true},
	{"user@example.XN--P1AI", true},
	{strings.Repeat("a", 64) + "@example.com", true},
	{"user@" + strings.Repeat("a", 63) + ".com", true},

	// Invalid
	{"invalid-email@brutils", false},
	{".startswithdot@domain.com", false},
	{"@domain.com", false},
	{"user@", false},
	{"user@.com", false},
	{"", false},
	{"plaintext", false},
	{"user@@domain.com", false},
	{"user@domain", false},
	{"user%special@domain.com", false},
	{"ab..c@example.com", false},
	{"ab.@example.com", false},
	{"ab'@example.com", false},
	{"user@example..com", false},
	{"user@-example.com", false},
	{"user@example-.com", false},
	{"user@example.c", false},
	{"user@example.xn--", false},
	{"user@example.com\n", false},
	{" user@example.com", false},
	{strings.Repeat("a", 65) + "@example.com", false},
	{"user@" + strings.Repeat("a", 64) + ".com", false},
	{"user@example." + strings.Repeat("a", 64), false},
	{"user@" + strings.Repeat(strings.Repeat("a", 60)+".", 5) + "com", false},
}

func TestValidate(t *testing.T) {
	for _, table := range tables {
		if res := email.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}
