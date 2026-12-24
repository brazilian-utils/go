package phone_test

import (
	"fmt"
	"testing"

	"github.com/brazilian-utils/go/areacode"
	"github.com/brazilian-utils/go/phone"
)

var isValidTests = []struct {
	input    string
	kinds    []string
	expected bool
}{
	// Mobile (11 digits, DDD + 9 + 8 digits)
	{"11994029275", nil, true},
	{"11994029275", []string{"mobile"}, true},
	{"11994029275", []string{"landline"}, false},

	// Landline (10 digits, DDD + 2-5 + 7 digits)
	{"1635014415", nil, true},
	{"1635014415", []string{"landline"}, true},
	{"1635014415", []string{"mobile"}, false},

	// Invalid
	{"123", nil, false},
	{"", nil, false},
	{"0035014415", nil, false}, // DDD starts with 0
	{"1005014415", nil, false}, // DDD second digit is 0
	{"1165014415", nil, true},  // Landline prefix 6 valid (Anatel Res. 749/2022 art. 11, I, "a")
	{"1175014415", nil, false}, // Landline prefix 7 invalid
	{"11994029275a", nil, false},

	// From cases/phone.json (a subset checked against reference JS/Python/Ruby)
	{"48976579784", nil, true},
	{"48976579785", nil, true},
	{"00000000000", nil, false},
	{"3147981464", nil, true},
	{"3147981465", nil, true},
	{"0000000000", nil, false},
	{"38942432195", nil, true},
	{"38942432196", nil, true},
	{"48976-5797", nil, false},
	{"31479-8146", nil, false},
	{"38942-4321", nil, false},
	{"   ", nil, false},
	{"abc", nil, false},

	// A DDD in use, whatever the country code and the mask
	{"20987654321", nil, false},
	{"2330000000", nil, false},
	{"+55 (11) 98765-4321", nil, true},
	{"0055 11 98765-4321", nil, true},
	{"11.98765/4321", nil, true},
	{"11_987654321", nil, false},

	// Mobile first digit 7, 8 or 9
	{"11712345678", nil, true},
	{"11612345678", nil, false},

	{"0055 4004-1234", []string{"service"}, true},
	{"112", []string{"service"}, true},
	{"112", nil, false},
	{"11994029275", []string{}, false},
	{"11994029275", []string{"other"}, false},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		var res bool
		if table.kinds == nil {
			res = phone.IsValid(table.input)
		} else {
			res = phone.IsValid(table.input, phone.IsValidOptions{Kinds: table.kinds})
		}
		if res != table.expected {
			t.Errorf("Failing for %v kinds=%v \t Expected: %v | Received: %v", table.input, table.kinds, table.expected, res)
		}
	}
}

func TestIsValidLandline(t *testing.T) {
	landlineTests := []struct {
		input    string
		expected bool
	}{
		{"(11) 3000-0000", true},
		{"1130000000", true},
		{"+55 11 3000-0000", true},
		{"2330000000", false},
		{"1170000000", false},
		{"11987654321", false},
		{"113000000", false},
		{"", false},
	}
	for _, table := range landlineTests {
		if res := phone.IsValidLandline(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestIsValidMobile(t *testing.T) {
	mobileTests := []struct {
		input    string
		expected bool
	}{
		{"(11) 98765-4321", true},
		{"+55 11 98765-4321", true},
		{"5511987654321", true},
		{"1130000000", false},
		{"1198765432", false},
		{"11700123456", true},
		{"11612345678", false},
		{"20987654321", false},
		{"", false},
	}
	for _, table := range mobileTests {
		if res := phone.IsValidMobile(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestIsValidMobileVersion2(t *testing.T) {
	for input, expected := range map[string]bool{
		"11712345678": true,
		"11912345678": true,
		"11701234567": true,
		"11700123456": false,
		"11612345678": false,
	} {
		if res := phone.IsValidMobile(input, phone.IsValidMobileOptions{Version: 2}); res != expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", input, expected, res)
		}
		if res := phone.IsValid(input, phone.IsValidOptions{MobileVersion: 2}); res != expected {
			t.Errorf("Failing for %v in IsValid \t Expected: %v | Received: %v", input, expected, res)
		}
	}
}

func TestIsValidService(t *testing.T) {
	serviceTests := []struct {
		input    string
		expected bool
	}{
		{"08001234567", true},
		{"0800 123 4567", true},
		{"40041234", true},
		{"+55 190", true},
		{"+55 0800 123 4567", true},
		{"0055 4004-1234", true},
		{"0800.123.4567", true},
		{"0800a1234567", false},
		{"11987654321", false},
		{"0800123456", false},
		{"911", false},
		{"", false},
	}
	for _, table := range serviceTests {
		if res := phone.IsValidService(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var formatTests = []struct {
	input    interface{}
	expected string
}{
	{"98888", "98888"},
	{"+5511988887777", "11988-8877"},
	{988887777, "98888-7777"},
	{-988887777, ""},
	{1.5, ""},
	{nil, ""},
	{"988887777", "98888-7777"},
	{"98888777", "98888-777"},
	{"", ""},
	{"1130000000", "11300-0000"},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := phone.Format(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var formatMaskTests = []struct {
	input      interface{}
	mask       string
	expected   string
	obfuscated string
}{
	{"988887766", "sn", "98888-7766", "*****-**66"},
	{"988887766", "unknown", "98888-7766", "*****-**66"},
	{"119", "nanp", "(11) 9", "(11) *"},
	{"1130001234", "nanp", "(11) 3000-1234", "(11) ****-**34"},
	{"+55 11 98888-7766", "nanp", "(11) 98888-7766", "(11) *****-**66"},
	{11988887766, "e164", "+5511988887766", "+5511*******66"},
	{"1130001234", "e164", "+551130001234", "+5511******34"},
	{"+55 11 9", "e164", "+55119", "+5511*"},
	{"0800 123 4567", "e164", "0800 123 4567", "0800 *** **67"},
	{"", "e164", "", ""},
	{"1130001234", "international", "+55 11 3000-1234", "+55 11 ****-**34"},
	{"5511988887766", "international", "+55 11 98888-7766", "+55 11 *****-**66"},
	{"40041234", "international", "4004-1234", "4004-**34"},
	{"+55", "international", "", ""},
	{"0800123", "service", "0800 123", "0800 ***"},
	{"40041", "service", "4004-1", "4004-*"},
	{"190", "service", "190", "190"},
	{"12345678", "service", "12345678", "********"},
	{"5508001234567", "auto", "0800 123 4567", "0800 *** **67"},
	{"+5511988887766", "auto", "+55 11 98888-7766", "+55 11 *****-**66"},
	{"55988887766", "auto", "(55) 98888-7766", "(55) *****-**66"},
	{"988887766", "auto", "98888-7766", "*****-**66"},
	{"11988887766", "ddd", "(11)98888-7766", "(11)*****-**66"},
	{"1130001234", "ddd", "(11)3000-1234", "(11)****-**34"},
	{"988887766", "ddd", "", ""},
}

func TestFormatMask(t *testing.T) {
	for _, table := range formatMaskTests {
		if res := phone.Format(table.input, phone.FormatOptions{Mask: table.mask}); res != table.expected {
			t.Errorf("Failing for %v %v \t Expected: %v | Received: %v", table.input, table.mask, table.expected, res)
		}
		if res := phone.Format(table.input, phone.FormatOptions{Mask: table.mask, Obfuscate: true}); res != table.obfuscated {
			t.Errorf("Failing for %v %v obfuscated \t Expected: %v | Received: %v", table.input, table.mask, table.obfuscated, res)
		}
	}
}

var removeSymbolsTests = []struct {
	input    string
	expected string
}{
	{"(11)99402-9275", "11994029275"},
	{"(11) 99402-9275", "11994029275"},
	{"+55 11 99402-9275", "5511994029275"},
}

func TestRemoveSymbols(t *testing.T) {
	for _, table := range removeSymbolsTests {
		if res := phone.RemoveSymbols(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var removeCodeTests = []struct {
	input    string
	expected string
}{
	{"5511994029275", "11994029275"},
	{"1635014415", "1635014415"},
	{"+5511994029275", "11994029275"}, // "+" is part of the country code, not kept
}

func TestRemoveInternationalDialingCode(t *testing.T) {
	for _, table := range removeCodeTests {
		if res := phone.RemoveInternationalDialingCode(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var parseTests = []struct {
	input    interface{}
	expected string
}{
	{"(11) 98888-7777", "11988887777"},
	{"98888-7777", "988887777"},
	{"+55 11 98888-7777", "11988887777"},
	{"005511988887777", "11988887777"},
	{"551130000000", "1130000000"},
	{"55988887777", "55988887777"},
	{"0800 123 4567", "08001234567"},
	{"11988887777123", "11988887777"},
	{"+55", ""},
	{"+55 11 9", "119"},
	{"0055 (11) 98888", "1198888"},
	{"+55 55 9", "559"},
	{11988887777, "11988887777"},
	{-11988887777, ""},
	{1.5, ""},
	{nil, ""},
	{"", ""},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := phone.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestGenerate(t *testing.T) {
	for i := 0; i < 1000; i++ {
		if res := phone.Generate("mobile"); !phone.IsValidMobile(res) || res[2] != '9' {
			t.Errorf("Generated invalid mobile number: %v", res)
		}
		if res := phone.Generate("landline"); !phone.IsValidLandline(res) || res[2] == '6' {
			t.Errorf("Generated invalid landline number: %v", res)
		}
		if res := phone.Generate("service"); !phone.IsValidService(res) {
			t.Errorf("Generated invalid service number: %v", res)
		}
		if res := phone.Generate(); !phone.IsValid(res) {
			t.Errorf("Generated invalid phone number: %v", res)
		}
	}
}

// The DDDs accepted are the ones of the areacode package.
func TestDDDsInUse(t *testing.T) {
	for ddd := 10; ddd < 100; ddd++ {
		expected := areacode.GetInfo(ddd) != nil
		if res := phone.IsValidLandline(fmt.Sprintf("%d30000000", ddd)); res != expected {
			t.Errorf("Failing for DDD %d \t Expected: %v | Received: %v", ddd, expected, res)
		}
	}
}

func TestIsValidServicePublicUtility(t *testing.T) {
	for _, code := range []string{"102", "103", "112", "116", "129", "174", "190", "195"} {
		if !phone.IsValidService(code) {
			t.Errorf("Expected %v to be a valid service number", code)
		}
	}
	for _, code := range []string{"101", "107", "137", "140", "143", "144", "200", "911"} {
		if phone.IsValidService(code) {
			t.Errorf("Expected %v not to be a valid service number", code)
		}
	}
}
