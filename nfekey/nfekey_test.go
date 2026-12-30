package nfekey_test

import (
	"testing"

	"github.com/brazilian-utils/go/nfekey"
)

var validKey = "35170458716523000119550010000000121000123458"

var formatTests = []struct {
	input    interface{}
	expected string
}{
	{validKey, "3517 0458 7165 2300 0119 5500 1000 0000 1210 0012 3458"},
	{"NFe" + validKey, "3517 0458 7165 2300 0119 5500 1000 0000 1210 0012 3458"},
	{"12345", "1234 5"},
	{12345, "1234 5"},
	{-1, ""},
	{1.5, ""},
	{nil, ""},
	{"35260712abc34501de35550010000001231102030403", "3526 0712 ABC3 4501 DE35 5500 1000 0001 2311 0203 0403"},
	{"35260712ABC34501DEA5", "3526 0712 ABC3 4501 DE5"},
	{"", ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := nfekey.Format(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var isValidTests = []struct {
	input    string
	expected bool
}{
	{validKey, true},
	{"3517 0458 7165 2300 0119 5500 1000 0000 1210 0012 3458", true},
	{"NFe" + validKey, true},
	{" nfe" + validKey + " ", true},
	{"3517.0458-7165/2300 0119.5500.1000.0000.1210.0012 - 3458", true},
	// Alphanumeric CNPJ.
	{"35260712ABC34501DE35550010000001231102030403", true},
	{"35260712abc34501de35550010000001231102030403", true},
	{"NFe3526 0712 ABC3 4501 DE35 5500 1000 0001 2311 0203 0403", true},
	{"351 70458716523000119550010000000121000123458", false},
	{"3517 0458 7165 2300 0119 5500 1000 0000 1210 00123 458", false},
	{"3517,0458,7165,2300,0119,5500,1000,0000,1210,0012,3458", false},
	{"NFSe" + validKey, false},
	// Emission types the model does not have.
	{"35170458716523000119570010000000122000123453", false},
	{"35170458716523000119630010000000123000123450", false},
	{"35170458716523000119550010000000001000123457", false},
	{"3517045871652300011955001000000012100012345", false},
	{"", false},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := nfekey.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

// tpEmisTests cover every tpEmis digit of model 55, that has 1 to 7 and 9; each is validKey with only the
// tpEmis digit and the trailing check digit changed.
var tpEmisTests = []struct {
	input    string
	expected bool
}{
	{"35170458716523000119550010000000120000123450", false}, // tpEmis=0
	{"35170458716523000119550010000000121000123458", true},  // tpEmis=1
	{"35170458716523000119550010000000122000123456", true},  // tpEmis=2
	{"35170458716523000119550010000000123000123454", true},  // tpEmis=3
	{"35170458716523000119550010000000124000123452", true},  // tpEmis=4
	{"35170458716523000119550010000000125000123450", true},  // tpEmis=5
	{"35170458716523000119550010000000126000123459", true},  // tpEmis=6
	{"35170458716523000119550010000000127000123457", true},  // tpEmis=7
	{"35170458716523000119550010000000128000123455", false}, // tpEmis=8
	{"35170458716523000119550010000000129000123453", true},  // tpEmis=9
}

func TestIsValidTpEmisRange(t *testing.T) {
	for _, table := range tpEmisTests {
		if res := nfekey.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

// cNFTests cover MOC rule B03-10: cNF (the 8-digit numeric code) must
// not be all-repeated, an ascending sequence, or equal to
// nNF, but only for models 55/65 -- a model-57 (CT-e) key is unaffected.
var cNFTests = []struct {
	name     string
	input    string
	expected bool
}{
	{"model 55, all-repeated cNF", "35170458716523000119550010000000121111111113", false},
	{"model 55, ascending cNF", "35170458716523000119550010000000121012345671", false},
	{"model 55, descending cNF is fine", "35170458716523000119550010000000121876543215", true},
	{"model 55, cNF == nNF", "35170458716523000119550010000000121000000127", false},
	{"model 57 (CT-e), all-repeated cNF is fine", "35170458716523000119570010000000121111111110", true},
}

func TestIsValidCNFRule(t *testing.T) {
	for _, table := range cNFTests {
		if res := nfekey.IsValid(table.input); res != table.expected {
			t.Errorf("%s: Failing for %v \t Expected: %v | Received: %v", table.name, table.input, table.expected, res)
		}
	}
}

func TestGetInfo(t *testing.T) {
	info := nfekey.GetInfo(validKey)
	if info == nil {
		t.Fatal("Expected non-nil info")
	}
	if info.StateCode != "SP" || info.Year != 2017 || info.Month != 4 ||
		info.TaxID != "58716523000119" || info.Model != "55" || info.Series != 1 ||
		info.Number != 12 || info.EmissionType != 1 || info.Code != "00012345" || info.CheckDigit != 8 {
		t.Errorf("Unexpected info: %+v", info)
	}

	if nfekey.GetInfo("35170458716523000119550010000000121000123459") != nil {
		t.Error("Expected nil for wrong check digit")
	}
	if info.AuthorizationSite != nil {
		t.Errorf("Expected no authorization site for model 55, got %d", *info.AuthorizationSite)
	}

	nfcom := nfekey.GetInfo("35170458716523000119620010000000121000123450")
	if nfcom == nil || nfcom.AuthorizationSite == nil || *nfcom.AuthorizationSite != 0 || nfcom.Code != "0012345" {
		t.Errorf("Unexpected info for model 62: %+v", nfcom)
	}

	alphanumeric := nfekey.GetInfo("35260712abc34501de35550010000001231102030403")
	if alphanumeric == nil || alphanumeric.TaxID != "12ABC34501DE35" || alphanumeric.Number != 123 || alphanumeric.Code != "10203040" {
		t.Errorf("Unexpected info for an alphanumeric CNPJ: %+v", alphanumeric)
	}

	if nfekey.GetInfo("") != nil {
		t.Error("Expected nil for empty input")
	}
}

var parseTests = []struct {
	input    interface{}
	expected string
}{
	{"3517 0458 7165 2300 0119 5500 1000 0000 1210 0012 3458", validKey},
	{"NFe" + validKey, validKey},
	{"3517 0458", "35170458"},
	{" nf3e" + validKey, validKey},
	{validKey + "99", validKey},
	{"35260712abc34501de35550010000001231102030403", "35260712ABC34501DE35550010000001231102030403"},
	{"A35260712ABC34501DEA5", "35260712ABC34501DE5"},
	{35170458, "35170458"},
	{-35170458, ""},
	{1.5, ""},
	{nil, ""},
	{"", ""},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := nfekey.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestIsValidMonth(t *testing.T) {
	// validKey with only the month and the check digit changed.
	for _, key := range []string{"35170058716523000119550010000000121000123453", "35171358716523000119550010000000121000123457"} {
		if nfekey.IsValid(key) {
			t.Errorf("Expected %v not to be valid", key)
		}
	}
}

func TestFormatPad(t *testing.T) {
	expected := "0000 0000 0000 0000 0000 0000 0000 0000 0000 0000 0123"
	if res := nfekey.Format("123", nfekey.FormatOptions{Pad: true}); res != expected {
		t.Errorf("Expected: %v | Received: %v", expected, res)
	}
	if res := nfekey.Format("", nfekey.FormatOptions{Pad: true}); res != "" {
		t.Errorf("Expected empty, got %v", res)
	}
}
