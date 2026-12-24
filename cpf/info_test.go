package cpf_test

import (
	"reflect"
	"testing"

	"github.com/brazilian-utils/go/cpf"
)

var getInfoTests = []struct {
	input    string
	expected *cpf.Info
}{
	{"123.456.789-09", &cpf.Info{Base: "12345678", FiscalRegion: "9", States: []string{"PR", "SC"}, CheckDigits: "09"}},
	{"12345678900", nil},
	{"12345678909", &cpf.Info{Base: "12345678", FiscalRegion: "9", States: []string{"PR", "SC"}, CheckDigits: "09"}},
	{"40152673113", &cpf.Info{Base: "40152673", FiscalRegion: "1", States: []string{"DF", "GO", "MT", "MS", "TO"}, CheckDigits: "13"}},
	{"73091462200", &cpf.Info{Base: "73091462", FiscalRegion: "2", States: []string{"AC", "AP", "AM", "PA", "RO", "RR"}, CheckDigits: "00"}},
	{"20581746317", &cpf.Info{Base: "20581746", FiscalRegion: "3", States: []string{"CE", "MA", "PI"}, CheckDigits: "17"}},
	{"91827364483", &cpf.Info{Base: "91827364", FiscalRegion: "4", States: []string{"AL", "PB", "PE", "RN"}, CheckDigits: "83"}},
	{"56473829598", &cpf.Info{Base: "56473829", FiscalRegion: "5", States: []string{"BA", "SE"}, CheckDigits: "98"}},
	{"37192048631", &cpf.Info{Base: "37192048", FiscalRegion: "6", States: []string{"MG"}, CheckDigits: "31"}},
	{"84620513717", &cpf.Info{Base: "84620513", FiscalRegion: "7", States: []string{"ES", "RJ"}, CheckDigits: "17"}},
	{"15937264819", &cpf.Info{Base: "15937264", FiscalRegion: "8", States: []string{"SP"}, CheckDigits: "19"}},
	{"60248175920", &cpf.Info{Base: "60248175", FiscalRegion: "9", States: []string{"PR", "SC"}, CheckDigits: "20"}},
	{"48301692065", &cpf.Info{Base: "48301692", FiscalRegion: "0", States: []string{"RS"}, CheckDigits: "65"}},
	{"280012389-38", &cpf.Info{Base: "28001238", FiscalRegion: "9", States: []string{"PR", "SC"}, CheckDigits: "38"}},
	{" 111 444 777 35\n", &cpf.Info{Base: "11144477", FiscalRegion: "7", States: []string{"ES", "RJ"}, CheckDigits: "35"}},
	{"00000000000", nil},
	{"111.111.111-11", nil},
	{"1234567890", nil},
	{"123456789090", nil},
	{"123.456.789-09a", nil},
	{"123_456_789_09", nil},
	{"", nil},
	{"__proto__", nil},
}

func TestGetInfo(t *testing.T) {
	for _, table := range getInfoTests {
		if res := cpf.GetInfo(table.input); !reflect.DeepEqual(res, table.expected) {
			t.Errorf("Failing for %q \t Expected: %+v | Received: %+v", table.input, table.expected, res)
		}
	}
}
