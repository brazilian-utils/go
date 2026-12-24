package gtin_test

import (
	"reflect"
	"testing"

	"github.com/brazilian-utils/go/gtin"
)

var isValidTests = []struct {
	input    string
	opts     []gtin.IsValidOptions
	expected bool
}{
	{"7890000000017", nil, true},
	{"17890000000014", []gtin.IsValidOptions{{Lengths: []int{8, 12, 13}}}, false},
	{"78912342", nil, true},
	{"061414112345", nil, true},
	{"7901234567891", nil, true},
	{"17890000000014", nil, true},
	{"6291041500213", nil, true},
	{"09524141234564", nil, true},
	{"7880000000018", nil, true},
	{"2000000000015", nil, true},
	{"9771234567003", nil, true},
	{"9780000000019", nil, true},
	{" 7890000000017\t", nil, true},
	{"", nil, false},
	{"SEM GTIN", nil, false},
	{"78912343", nil, false},
	{"061414112346", nil, false},
	{"7890000000018", nil, false},
	{"17890000000015", nil, false},
	{"789000017", nil, false},
	{"78900000017", nil, false},
	{"376104250021234569", nil, false},
	{"7 890000 000017", nil, false},
	{"789000000001X", nil, false},
	{"7890000000017", []gtin.IsValidOptions{{Lengths: []int{13}}}, true},
	{"78912342", []gtin.IsValidOptions{{Lengths: []int{13}}}, false},
	{"78912342", []gtin.IsValidOptions{{Lengths: []int{8, 14}}}, true},
	{"17890000000014", []gtin.IsValidOptions{{Lengths: []int{8, 14}}}, true},
	{"7890000000017", []gtin.IsValidOptions{{Lengths: []int{}}}, false},
	{"7890000000018", []gtin.IsValidOptions{{Lengths: []int{13}}}, false},
	{"78912342", []gtin.IsValidOptions{{}}, true},
	{"0000000000000", nil, false},
	{"00000000", nil, false},
	{"00000000000000", nil, false},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := gtin.IsValid(table.input, table.opts...); res != table.expected {
			t.Errorf("Failing for %q %+v \t Expected: %v | Received: %v", table.input, table.opts, table.expected, res)
		}
	}
}

var getInfoTests = []struct {
	input    string
	expected *gtin.Info
}{
	{"17890000000014", &gtin.Info{Type: "GTIN-14", Length: 14, Prefix: "789", IsBrazilian: true, IsRestrictedCirculation: false, CheckDigit: 4}},
	{"2000000000015", &gtin.Info{Type: "GTIN-13", Length: 13, Prefix: "200", IsBrazilian: false, IsRestrictedCirculation: true, CheckDigit: 5}},
	{"10000078912349", &gtin.Info{Type: "GTIN-14", Length: 14, Prefix: "789", IsBrazilian: true, IsRestrictedCirculation: false, CheckDigit: 9}},
	{"7890000000017", &gtin.Info{Type: "GTIN-13", Length: 13, Prefix: "789", IsBrazilian: true, IsRestrictedCirculation: false, CheckDigit: 7}},
	{"7901234567891", &gtin.Info{Type: "GTIN-13", Length: 13, Prefix: "790", IsBrazilian: true, IsRestrictedCirculation: false, CheckDigit: 1}},
	{"6291041500213", &gtin.Info{Type: "GTIN-13", Length: 13, Prefix: "629", IsBrazilian: false, IsRestrictedCirculation: false, CheckDigit: 3}},
	{"78912342", &gtin.Info{Type: "GTIN-8", Length: 8, Prefix: "789", IsBrazilian: true, IsRestrictedCirculation: false, CheckDigit: 2}},
	{"061414112345", &gtin.Info{Type: "GTIN-12", Length: 12, Prefix: "006", IsBrazilian: false, IsRestrictedCirculation: false, CheckDigit: 5}},
	{"09524141234564", &gtin.Info{Type: "GTIN-14", Length: 14, Prefix: "952", IsBrazilian: false, IsRestrictedCirculation: false, CheckDigit: 4}},
	{"00000078912342", &gtin.Info{Type: "GTIN-14", Length: 14, Prefix: "789", IsBrazilian: true, IsRestrictedCirculation: false, CheckDigit: 2}},
	{"  7890000000017\n", &gtin.Info{Type: "GTIN-13", Length: 13, Prefix: "789", IsBrazilian: true, IsRestrictedCirculation: false, CheckDigit: 7}},
	{"12345670", &gtin.Info{Type: "GTIN-8", Length: 8, Prefix: "123", IsBrazilian: false, IsRestrictedCirculation: false, CheckDigit: 0}},
	{"7880000000018", &gtin.Info{Type: "GTIN-13", Length: 13, Prefix: "788", IsBrazilian: false, IsRestrictedCirculation: false, CheckDigit: 8}},
	{"0789000000004", &gtin.Info{Type: "GTIN-13", Length: 13, Prefix: "078", IsBrazilian: false, IsRestrictedCirculation: false, CheckDigit: 4}},
	{"0200000000011", &gtin.Info{Type: "GTIN-13", Length: 13, Prefix: "020", IsBrazilian: false, IsRestrictedCirculation: true, CheckDigit: 1}},
	{"0400000000015", &gtin.Info{Type: "GTIN-13", Length: 13, Prefix: "040", IsBrazilian: false, IsRestrictedCirculation: true, CheckDigit: 5}},
	{"12000000000012", &gtin.Info{Type: "GTIN-14", Length: 14, Prefix: "200", IsBrazilian: false, IsRestrictedCirculation: true, CheckDigit: 2}},
	{"200000000004", &gtin.Info{Type: "GTIN-12", Length: 12, Prefix: "020", IsBrazilian: false, IsRestrictedCirculation: true, CheckDigit: 4}},
	{"01234565", &gtin.Info{Type: "GTIN-8", Length: 8, Prefix: "012", IsBrazilian: false, IsRestrictedCirculation: true, CheckDigit: 5}},
	{"20000004", &gtin.Info{Type: "GTIN-8", Length: 8, Prefix: "200", IsBrazilian: false, IsRestrictedCirculation: true, CheckDigit: 4}},
	{"10000008912340", &gtin.Info{Type: "GTIN-14", Length: 14, Prefix: "089", IsBrazilian: false, IsRestrictedCirculation: true, CheckDigit: 0}},
	{"0000000123457", &gtin.Info{Type: "GTIN-13", Length: 13, Prefix: "001", IsBrazilian: false, IsRestrictedCirculation: true, CheckDigit: 7}},
	{"", nil},
	{"   ", nil},
	{"SEM GTIN", nil},
	{"7 890000 000017", nil},
	{"789-0000-000017", nil},
	{"+7890000000017", nil},
	{"78900000000:0", nil},
	{"789123457", nil},
	{"178900000000143", nil},
	{"7890000000018", nil},
	{"17890000000013", nil},
	{"9521234500011", nil},
	{"0000000000000", nil},
}

func TestGetInfo(t *testing.T) {
	for _, table := range getInfoTests {
		if res := gtin.GetInfo(table.input); !reflect.DeepEqual(res, table.expected) {
			t.Errorf("Failing for %q \t Expected: %+v | Received: %+v", table.input, table.expected, res)
		}
	}
}
