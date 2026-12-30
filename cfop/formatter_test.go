package cfop_test

import (
	"testing"

	"github.com/brazilian-utils/go/cfop"
)

var formatTests = []struct {
	input    interface{}
	opts     []cfop.FormatOptions
	expected string
}{
	{"5102", nil, "5.102"},
	{5102, nil, "5.102"},
	{"5.102", nil, "5.102"},
	{"51", nil, "5.1"},
	{"5", nil, "5"},
	{"", nil, ""},
	{"", []cfop.FormatOptions{{Pad: true}}, ""},
	{"2", []cfop.FormatOptions{{Pad: true}}, "0.002"},
	{"102", []cfop.FormatOptions{{Pad: true}}, "0.102"},
	{"5102", []cfop.FormatOptions{{Pad: true}}, "5.102"},
	{102, []cfop.FormatOptions{{Pad: true}}, "0.102"},
	{nil, nil, ""},
	{nil, []cfop.FormatOptions{{Pad: true}}, ""},
	{"abc5102", nil, "5.102"},
	{"5102999", nil, "5.102"},
	{-5102, nil, ""},
	{5102.5, nil, ""},
	{9007199254740992, nil, ""},
	{-5102, []cfop.FormatOptions{{Pad: true}}, ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := cfop.Format(table.input, table.opts...); res != table.expected {
			t.Errorf("Failing for %#v %+v \t Expected: %q | Received: %q", table.input, table.opts, table.expected, res)
		}
	}
}
