package ncm_test

import (
	"testing"

	"github.com/brazilian-utils/go/ncm"
)

var formatTests = []struct {
	input    string
	expected string
}{
	{"84713012", "8471.30.12"},
	{"8471.30.12", "8471.30.12"},
	{"84713", "8471.3"},
	{"", ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := ncm.Format(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var isValidTests = []struct {
	input    interface{}
	expected bool
}{
	{"22030000", true},
	{"2203.00.00", true},
	{"01012100", true},
	{" 2203.00.00 ", true},
	{"2203..00.00", true},
	{"2203-00/00", true},
	{22030000, true},
	{1012100, true},
	{"85181020", true},
	{"22.030000", false},
	{"2203.00.00.", false},
	{"2203_00_00", false},
	{-22030000, false},
	{22030000.5, false},
	{nil, false},
	{"12345678", false},
	{"2203000", false},
	{"abcdefgh", false},
	{"", false},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := ncm.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var parseTests = []struct {
	input    interface{}
	expected string
}{
	{"8471.30.12", "84713012"},
	{"84713012", "84713012"},
	{"84?ABC71.30.12abc", "84713012"},
	{"", ""},
	{"84713012999", "84713012"},
	{84713012, "84713012"},
	{-1, ""},
	{1.5, ""},
	{int64(9007199254740992), ""},
	{nil, ""},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := ncm.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var formatNumberTests = []struct {
	input    interface{}
	opts     []ncm.FormatOptions
	expected string
}{
	{1012100, []ncm.FormatOptions{{Pad: true}}, "0101.21.00"},
	{"1012100", []ncm.FormatOptions{{Pad: true}}, "0101.21.00"},
	{"", []ncm.FormatOptions{{Pad: true}}, ""},
	{-84713012, nil, ""},
	{-84713012, []ncm.FormatOptions{{Pad: true}}, ""},
	{int64(9007199254740992), nil, ""},
	{1.5, nil, ""},
	{nil, nil, ""},
}

func TestFormatNumber(t *testing.T) {
	for _, table := range formatNumberTests {
		if res := ncm.Format(table.input, table.opts...); res != table.expected {
			t.Errorf("Failing for %#v %+v \t Expected: %q | Received: %q", table.input, table.opts, table.expected, res)
		}
	}
}
