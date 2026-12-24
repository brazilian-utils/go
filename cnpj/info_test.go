package cnpj_test

import (
	"reflect"
	"testing"

	"github.com/brazilian-utils/go/cnpj"
)

var getInfoTests = []struct {
	input    string
	opts     []cnpj.GetInfoOptions
	expected *cnpj.Info
}{
	{"12.345.678/0001-95", nil, &cnpj.Info{Root: "12345678", Branch: "0001", CheckDigits: "95", IsInitialHeadquarters: true}},
	{"12.abc.345/01de-35", []cnpj.GetInfoOptions{{Version: 2}}, &cnpj.Info{Root: "12ABC345", Branch: "01DE", CheckDigits: "35", IsInitialHeadquarters: false}},
	{"12.ABC.345/01DE-35", nil, nil},
	{"12345678000195", nil, &cnpj.Info{Root: "12345678", Branch: "0001", CheckDigits: "95", IsInitialHeadquarters: true}},
	{"12345678000276", nil, &cnpj.Info{Root: "12345678", Branch: "0002", CheckDigits: "76", IsInitialHeadquarters: false}},
	{"00000001000136", nil, &cnpj.Info{Root: "00000001", Branch: "0001", CheckDigits: "36", IsInitialHeadquarters: true}},
	{"  12 345 678 0002 76  ", nil, &cnpj.Info{Root: "12345678", Branch: "0002", CheckDigits: "76", IsInitialHeadquarters: false}},
	{"12.345.678/0001-95", []cnpj.GetInfoOptions{{Version: 2}}, &cnpj.Info{Root: "12345678", Branch: "0001", CheckDigits: "95", IsInitialHeadquarters: true}},
	{"12345678000195", []cnpj.GetInfoOptions{{Version: 3}}, &cnpj.Info{Root: "12345678", Branch: "0001", CheckDigits: "95", IsInitialHeadquarters: true}},
	{"12.ABC.345/01DE-35", []cnpj.GetInfoOptions{{Version: 2}}, &cnpj.Info{Root: "12ABC345", Branch: "01DE", CheckDigits: "35", IsInitialHeadquarters: false}},
	{"12abc34501de35", []cnpj.GetInfoOptions{{Version: 2}}, &cnpj.Info{Root: "12ABC345", Branch: "01DE", CheckDigits: "35", IsInitialHeadquarters: false}},
	{"AB.12C.D34/0001-84", []cnpj.GetInfoOptions{{Version: 2}}, &cnpj.Info{Root: "AB12CD34", Branch: "0001", CheckDigits: "84", IsInitialHeadquarters: true}},
	{"AA345678/000A-29", []cnpj.GetInfoOptions{{Version: 2}}, &cnpj.Info{Root: "AA345678", Branch: "000A", CheckDigits: "29", IsInitialHeadquarters: false}},
	{"12.345.678/000A-08", []cnpj.GetInfoOptions{{Version: 2}}, &cnpj.Info{Root: "12345678", Branch: "000A", CheckDigits: "08", IsInitialHeadquarters: false}},
	{"12.ABC.345/01DE-35", []cnpj.GetInfoOptions{{}}, nil},
	{"12.ABC.345/01DE-35", []cnpj.GetInfoOptions{{Version: 1}}, nil},
	{"12345678000190", nil, nil},
	{"12ABC34501DE34", []cnpj.GetInfoOptions{{Version: 2}}, nil},
	{"12ABC34501DE3A", []cnpj.GetInfoOptions{{Version: 2}}, nil},
	{"00000000000000", nil, nil},
	{"11111111111111", []cnpj.GetInfoOptions{{Version: 2}}, nil},
	{"1234567800019", nil, nil},
	{"123456780001955", nil, nil},
	{"12.345.678/0001-95x", nil, nil},
	{"12_345_678_0001_95", nil, nil},
	{"", nil, nil},
}

func TestGetInfo(t *testing.T) {
	for _, table := range getInfoTests {
		if res := cnpj.GetInfo(table.input, table.opts...); !reflect.DeepEqual(res, table.expected) {
			t.Errorf("Failing for %q %+v \t Expected: %+v | Received: %+v", table.input, table.opts, table.expected, res)
		}
	}
}
