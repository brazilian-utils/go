package certidao_test

import (
	"testing"

	"github.com/brazilian-utils/go/certidao"
)

var formatTests = []struct {
	input    interface{}
	expected string
}{
	{"10453901552013100012021000012321", "104539 01 55 2013 1 00012 021 0000123 21"},
	{"104539.01.55.2013.1.00012.021.0000123-21", "104539 01 55 2013 1 00012 021 0000123 21"},
	{"10453901", "104539 01"},
	{"", ""},
	{104539015520, "104539 01 55 20"},
	{-1, ""},
	{1.5, ""},
	{9007199254740992, ""},
	{nil, ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := certidao.Format(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var isValidTests = []struct {
	input    string
	expected bool
}{
	{"10453901552013100012021000012321", true},
	{"104539 01 55 2013 1 00012 021 0000123 21", true},
	{"094003 01 55 2011 1 00110 002 0051917 43", true},
	{"10453901552013100012021000012322", false},
	{"104539015520131000120210000123", false},
	{"", false},
	// Check digits with a remainder of 10, read as 1
	{"82668301552015209245842999011418", true},
	{"79975401552015772710866666109571", true},
	{"10453901552013700012021000012315", true},
	{" 104539-01/55..2013 1 00012 021 0000123 21\n", true},
	{"1045.3901.5520.1310.0012.0210.0001.2321", false}, // separators inside the groups
	{"104539#01#55#2013#1#00012#021#0000123#21", false},
	{"10453901552013000012021000012387", false}, // book type 0
	{"09400301542011100110002005191744", false}, // service 54
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := certidao.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestIsValidAccept(t *testing.T) {
	const birth = "104539 01 55 2013 1 00012 021 0000123 21"
	tests := []struct {
		input    string
		accept   []string
		expected bool
	}{
		{birth, nil, true},
		{birth, []string{"birth"}, true},
		{birth, []string{"death", "birth"}, true},
		{birth, []string{"death"}, false},
		{birth, []string{}, false},
		{"10453901552013800012021000012343", []string{"emancipation"}, true},
		{"10453901552013800012021000012343", []string{"other"}, false},
		{"10453901552013900012021000012398", []string{"interdiction"}, true},
		{"123456", []string{"birth"}, false},
	}
	for _, table := range tests {
		if res := certidao.IsValid(table.input, certidao.IsValidOptions{Accept: table.accept}); res != table.expected {
			t.Errorf("Failing for %v %v \t Expected: %v | Received: %v", table.input, table.accept, table.expected, res)
		}
	}
}

func TestGetInfo(t *testing.T) {
	info := certidao.GetInfo("104539 01 55 2013 1 00012 021 0000123 21")
	if info == nil {
		t.Fatal("Expected non-nil info")
	}
	if info.RegistryCNS != "104539" || info.Acervo != "01" || info.Service != "55" ||
		info.Year != 2013 || info.Type != "birth" || info.TypeCode != 1 ||
		info.Book != "00012" || info.Page != "021" || info.Term != "0000123" || info.CheckDigits != "21" {
		t.Errorf("Unexpected info: %+v", info)
	}

	info2 := certidao.GetInfo("094300 01 55 2010 1 00020 112 0000120-87")
	if info2 == nil {
		t.Fatal("Expected non-nil info")
	}
	if info2.RegistryCNS != "094300" || info2.Book != "00020" || info2.Page != "112" || info2.Term != "0000120" || info2.CheckDigits != "87" {
		t.Errorf("Unexpected info: %+v", info2)
	}

	if certidao.GetInfo("10453901552013100012021000012322") != nil {
		t.Error("Expected nil for wrong check digits")
	}
	if certidao.GetInfo("not-a-matricula") != nil {
		t.Error("Expected nil for garbage input")
	}
	if certidao.GetInfo("") != nil {
		t.Error("Expected nil for empty input")
	}
}

var parseTests = []struct {
	input    interface{}
	expected string
}{
	{"104539 01 55 2013 1 00012 021 0000123 21", "10453901552013100012021000012321"},
	{"104539.01.55.2013.1.00012.021.0000123-21abc", "10453901552013100012021000012321"},
	{"10453901552013100012021000012321999", "10453901552013100012021000012321"},
	{"", ""},
	{104539015520, "104539015520"},
	{-1, ""},
	{1.5, ""},
	{9007199254740992, ""},
	{nil, ""},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := certidao.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}
