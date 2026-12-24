package cbo_test

import (
	"testing"

	"github.com/brazilian-utils/go/cbo"
)

var formatTests = []struct {
	input    interface{}
	opts     []cbo.FormatOptions
	expected string
}{
	{"212405", nil, "2124-05"},
	{212405, nil, "2124-05"},
	{"2124-05", nil, "2124-05"},
	{"999999", nil, "9999-99"},
	{"", nil, ""},
	{"2", nil, "2"},
	{"2124", nil, "2124"},
	{"21240", nil, "2124-0"},
	{21, nil, "21"},
	{10205, nil, "1020-5"},
	{"2124059999", nil, "2124-05"},
	{"", []cbo.FormatOptions{{Pad: true}}, ""},
	{"5", []cbo.FormatOptions{{Pad: true}}, "0000-05"},
	{"10205", []cbo.FormatOptions{{Pad: true}}, "0102-05"},
	{"212405", []cbo.FormatOptions{{Pad: true}}, "2124-05"},
	{5, []cbo.FormatOptions{{Pad: true}}, "0000-05"},
	{10205, []cbo.FormatOptions{{Pad: true}}, "0102-05"},
	{"10205", []cbo.FormatOptions{{Pad: false}}, "1020-5"},
	{nil, nil, ""},
	{nil, []cbo.FormatOptions{{Pad: true}}, ""},
	{"abc212405", nil, "2124-05"},
	{"21.24/05", nil, "2124-05"},
	{-212405, nil, ""},
	{2124.05, nil, ""},
	{9007199254740992, nil, ""},
	{-212405, []cbo.FormatOptions{{Pad: true}}, ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := cbo.Format(table.input, table.opts...); res != table.expected {
			t.Errorf("Failing for %#v %+v \t Expected: %q | Received: %q", table.input, table.opts, table.expected, res)
		}
	}
}
