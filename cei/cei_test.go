package cei_test

import (
	"testing"

	"github.com/brazilian-utils/go/cei"
)

var formatTests = []struct {
	input    interface{}
	expected string
}{
	{"277297118187", "27.729.71181/87"},
	{"11.583.00249/85", "11.583.00249/85"},
	{"27729", "27.729"},
	{"", ""},
	{277297118187, "27.729.71181/87"},
	{-1, ""},
	{1.5, ""},
	{9007199254740992, ""},
	{nil, ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := cei.Format(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var isValidTests = []struct {
	input    interface{}
	expected bool
}{
	{"11.583.00249/85", true},
	{"115830024985", true},
	{"277297118187", true},
	{"115830024984", false},
	{"000000000000", false},
	{"1234567890", false},
	{"aa.583.00249/85", false},
	{"", false},
	{277297118187, true},
	{" 27729 - 7118187\n", true},
	{"115.830.02498/5", false}, // separators inside the groups
	{"27#729#71181/87", false},
	{-277297118187, false},
	{336854, false},
	{nil, false},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := cei.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var parseTests = []struct {
	input    interface{}
	expected string
}{
	{"27.729.71181/87", "277297118187"},
	{"277297118187", "277297118187"},
	{"27.?ABC729.71181/87abc", "277297118187"},
	{"", ""},
	{"277297118187999", "277297118187"},
	{277297118187, "277297118187"},
	{-1, ""},
	{1.5, ""},
	{9007199254740992, ""},
	{nil, ""},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := cei.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}
