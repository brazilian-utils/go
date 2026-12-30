package cpf_test

import (
	"testing"

	"github.com/brazilian-utils/go/cpf"
)

var tables = []struct {
	input    string
	expected bool
}{
	{"000111", false},
	{"00000000000", false},
	{"11111111111", false},
	{"22222222222", false},
	{"33333333333", false},
	{"44444444444", false},
	{"55555555555", false},
	{"66666666666", false},
	{"77777777777", false},
	{"88888888888", false},
	{"99999999999", false},
	{"403644788290", false},
	{"40364478829", true},
	{"962.718.458-60", true},

	// Formatted repeated-digit sequences: the blacklist used to be checked
	// against the raw (formatted) input, which never matched, letting these
	// slip past even though they mathematically satisfy the checksum.
	{"000.000.000-00", false},
	{"111.111.111-11", false},

	// Separators only between the groups of the mask, and whitespace around
	{" 403 644.788--29\n", true},
	{"403/644/788/29", true},
	{"4036.44788-29", false},
	{"403.644.788-29.", false},
	{"foo391.838.38test0-66", false},
	{"!40364478829", false},
	{"40364478829!", false},
}

func TestValidate(t *testing.T) {
	for _, table := range tables {
		if res := cpf.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}
