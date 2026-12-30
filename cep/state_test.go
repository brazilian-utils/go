package cep_test

import (
	"testing"

	"github.com/brazilian-utils/go/cep"
)

// getStateTests has the code of the state each CEP belongs to, or "" for none.
var getStateTests = []struct {
	input    interface{}
	expected string
}{
	{"01310-100", "SP"},
	{"72800-000", "GO"},
	{"78900-000", ""},
	{20040020, "RJ"},
	{"92.500-000", "RS"},
	{"70 040 010", "DF"},
	{" 01310-100 ", "SP"},
	{"0131/0100", "SP"},
	{"69300-000", "RR"},
	{"69050000", "AM"},
	{"69650000", "AM"},
	{"72799999", "DF"},
	{"73350000", "DF"},
	{"72900000", "GO"},
	{"73700000", "GO"},
	{"74000000", "GO"},
	{"10000000", "SP"},
	{"01000000", "SP"},
	{"68899999", "PA"},
	{"68900000", "AP"},
	{"69900000", "AC"},
	{"76800000", "RO"},
	{"78899999", "MT"},
	{"79000000", "MS"},
	{"99999999", "RS"},
	{"00000000", ""},
	{"00999999", ""},
	{"78950000", ""},
	{"78999999", ""},
	{"12345", ""},
	{"013101000", ""},
	{"", ""},
	{"abc01310100", ""},
	{"01310-10a", ""},
	{"CEP 01310-100", ""},
	{"__proto__", ""},
	{1310100, ""},
	{-20040020, ""},
	{2004002.5, ""},
	{nil, ""},
}

func TestGetState(t *testing.T) {
	for _, table := range getStateTests {
		res := ""
		if s := cep.GetState(table.input); s != nil {
			res = s.Code
		}
		if res != table.expected {
			t.Errorf("Failing for %#v \t Expected: %q | Received: %q", table.input, table.expected, res)
		}
	}
}
