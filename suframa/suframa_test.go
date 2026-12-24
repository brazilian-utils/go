package suframa_test

import (
	"testing"

	"github.com/brazilian-utils/go/suframa"
)

var formatTests = []struct {
	input    interface{}
	opts     []suframa.FormatOptions
	expected string
}{
	{"123456789", nil, "12.3456.789"},
	{"10001018", nil, "10.0010.18"},
	{"10001018", []suframa.FormatOptions{{Pad: true}}, "01.0001.018"},
	{-101234567, nil, ""},
	{"", nil, ""},
	{"2", nil, "2"},
	{"205", nil, "20.5"},
	{"205678", nil, "20.5678"},
	{"2056781", nil, "20.5678.1"},
	{"205678106", nil, "20.5678.106"},
	{"20.5678.10-6", nil, "20.5678.106"},
	{"20#Error*&@#5678#Char!106", nil, "20.5678.106"},
	{205, nil, "20.5"},
	{205678106, nil, "20.5678.106"},
	{10001018, nil, "10.0010.18"},
	{10001018, []suframa.FormatOptions{{Pad: true}}, "01.0001.018"},
	{"1", []suframa.FormatOptions{{Pad: true}}, "00.0000.001"},
	{"205678106", []suframa.FormatOptions{{Pad: true}}, "20.5678.106"},
	{"10001018", []suframa.FormatOptions{{Pad: false}}, "10.0010.18"},
	{"205678106999", nil, "20.5678.106"},
	{-1, nil, ""},
	{1.5, nil, ""},
	{9007199254740992, nil, ""},
	{-101234567, []suframa.FormatOptions{{Pad: true}}, ""},
	{"", []suframa.FormatOptions{{Pad: true}}, ""},
	{"abc", []suframa.FormatOptions{{Pad: true}}, ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := suframa.Format(table.input, table.opts...); res != table.expected {
			t.Errorf("Failing for %#v %+v \t Expected: %q | Received: %q", table.input, table.opts, table.expected, res)
		}
	}
}

var parseTests = []struct {
	input    interface{}
	expected string
}{
	{"12.3456.789", "123456789"},
	{"20.5678.10-6", "205678106"},
	{"123456789", "123456789"},
	{"10001018", "10001018"},
	{123456789, "123456789"},
	{"12#Error*&@#3456#Char!789", "123456789"},
	{"123456789123", "123456789"},
	{"", ""},
	{10123456.7, ""},
	{-1, ""},
	{9007199254740992, ""},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := suframa.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %#v \t Expected: %q | Received: %q", table.input, table.expected, res)
		}
	}
}

var isValidTests = []struct {
	input    string
	expected bool
}{
	{"123456789", true},
	{"12.3456.789", true},
	{"10001018", true},
	{"001234560", false},
	{"", false},
	{"   ", false},
	{"1234567", false},
	{"0001018", false},
	{"1234567899", false},
	{"1234567090", false},
	{"12345678A9", false},
	{"12#3456#789", false},
	{"abcdefghi", false},
	{"123456780", false},
	{"205678105", false},
	{"10001019", false},
	{"100000011", false},
	{"600001301", false},
	{"000000000", false},
	{"000000019", false},
	{"01234560", false},
	{"010001018", true},
	{"101234015", true},
	{"205678106", true},
	{"601234308", true},
	{"20.5678.10-6", true},
	{"20 5678 10 6", true},
	{"1.0001.018", true},
	{"100000010", true},
	{"600001300", true},
	{"100000061", true},
	{"(12)3456789", false},
	{"12,3456,789", false},
	{"12*3456*789", false},
	{"1.23456789", false},
	{"123.456.789", false},
	{"-123456789", false},
	{"123456789.", false},
	{"123456788", false},
	{" 20--5678//10 6 ", true},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := suframa.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %q \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestGenerate(t *testing.T) {
	for i := 0; i < 200; i++ {
		if res := suframa.Generate(); len(res) != 9 || !suframa.IsValid(res) {
			t.Errorf("Generated an invalid registration: %q", res)
		}
	}
}
