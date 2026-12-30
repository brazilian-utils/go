package areacode_test

import (
	"reflect"
	"testing"

	"github.com/brazilian-utils/go/areacode"
)

func show(n *int) interface{} {
	if n == nil {
		return nil
	}
	return *n
}

func num(n int) *int { return &n }

var getByMunicipalityCodeTests = []struct {
	input    interface{}
	expected *int
}{
	{"3550308", num(11)},
	{"4122305", num(47)},
	{"3509502", num(19)},
	{"3304557", num(21)},
	{"1200401", num(68)},
	{"2605459", num(81)},
	{3518800, num(11)},
	{" 355-030-8 ", num(11)},
	{"3550308 SP", num(11)},
	{"5300108", num(61)},
	{"5212501", num(61)},
	{"5222203", num(61)},
	{"4213609", num(42)},
	{"4102604", num(49)},
	{"0000000", nil},
	{"355030", nil},
	{"35503080", nil},
	{"", nil},
	{"SP", nil},
	{-3550308, nil},
	{355030.8, nil},
}

func TestGetByMunicipalityCode(t *testing.T) {
	for _, table := range getByMunicipalityCodeTests {
		if res := areacode.GetByMunicipalityCode(table.input); !reflect.DeepEqual(res, table.expected) {
			t.Errorf("Failing for %#v \t Expected: %v | Received: %v", table.input, show(table.expected), show(res))
		}
	}
}
