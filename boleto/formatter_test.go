package boleto_test

import (
	"regexp"
	"testing"
	"time"

	"github.com/brazilian-utils/go/boleto"
)

var formatTests = []struct {
	input    interface{}
	opts     []boleto.FormatOptions
	expected string
}{
	{"10491443385511900000200000000141325230000093423", nil, "10491.44338 55119.000002 00000.000141 3 25230000093423"},
	{"846100000005246100291102005460339004695895061080", nil, "84610000000-5 24610029110-2 00546033900-4 69589506108-0"},
	{"104914", nil, "10491.4"},
	{104914, nil, "10491.4"},
	// Only a value of exactly 48 digits is an arrecadação
	{"846100000005", nil, "84610.00000 05"},
	{"84610000000246100291100054603390069589506108", nil, "84610.00000 02461.002911 00054.603390 0 69589506108"},
	{"846100000005246100291102005460339004695895061080123", nil, "84610.00000 05246.100291 10200.546033 9 00469589506108"},
	{"123456", []boleto.FormatOptions{{Pad: true}}, "00000.00000 00000.000000 00000.000000 0 00000000123456"},
	{"", nil, ""},
	{"abc", []boleto.FormatOptions{{Pad: true}}, ""},
	{-1, nil, ""},
	{1.5, nil, ""},
	{nil, []boleto.FormatOptions{{Pad: true}}, ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := boleto.Format(table.input, table.opts...); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var parseTests = []struct {
	input    interface{}
	expected string
}{
	{"10491.44338 55119.000002 00000.000141 3 25230000093423", "10491443385511900000200000000141325230000093423"},
	{"84610000000-5 24610029110-2 00546033900-4 69589506108-0", "846100000005246100291102005460339004695895061080"},
	{"104914433855119000002000000001413252300000934239", "10491443385511900000200000000141325230000093423"},
	{104914, "104914"},
	{"", ""},
	{-1, ""},
	{1.5, ""},
	{nil, ""},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := boleto.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestGenerate(t *testing.T) {
	tests := []struct {
		opts    []boleto.GenerateOptions
		pattern string
	}{
		{nil, `^\d{3}9\d{43}$`},
		{[]boleto.GenerateOptions{{Type: "bancario"}}, `^\d{3}9\d{43}$`},
		{[]boleto.GenerateOptions{{Type: "arrecadacao"}}, `^8[1-7][6-9]\d{45}$`},
	}
	for _, table := range tests {
		pattern := regexp.MustCompile(table.pattern)
		for i := 0; i < 500; i++ {
			generated := boleto.Generate(table.opts...)
			if !pattern.MatchString(generated) || !boleto.IsValid(generated) {
				t.Fatalf("Generated invalid boleto with %+v: %v", table.opts, generated)
			}
		}
	}
}

func TestGetInfo(t *testing.T) {
	tests := []struct {
		input     string
		reference string
		bankCode  string
		amount    int64
		dueDate   string
		ispb      string
	}{
		{"00190000090114971860168524522114675860000102656", "2018-07-01", "001", 102656, "2018-07-15", ""},
		{"00196758600001026560000001149718606852452211", "2018-07-01", "001", 102656, "2018-07-15", ""},
		// The factor means the next cycle for a reference date far ahead
		{"00190000090114971860168524522114675860000102656", "2028-02-12", "001", 102656, "2018-07-15", ""},
		{"00190000090114971860168524522114675860000102656", "2028-02-13", "001", 102656, "2043-03-06", ""},
		{"00190000090114971860168524522114675860000102656", "1980-01-01", "001", 102656, "2018-07-15", ""},
		// No fator de vencimento
		{"00191000000001026560000001149718606852452211", "2018-07-01", "001", 102656, "", ""},
		{"98800000060114971860168524522114100000018236120", "2018-07-01", "988", 0, "", "18236120"},
		{"98801000000182361200000001149718606852452211", "2018-07-01", "988", 0, "", "18236120"},
	}
	for _, table := range tests {
		reference, _ := time.Parse(time.DateOnly, table.reference)
		info := boleto.GetInfo(table.input, boleto.GetInfoOptions{ReferenceDate: reference})
		if info == nil {
			t.Errorf("Failing for %v \t Expected non-nil info", table.input)
			continue
		}
		dueDate := ""
		if info.DueDate != nil {
			dueDate = info.DueDate.Format(time.DateOnly)
		}
		if info.BankCode != table.bankCode || info.AmountCents != table.amount || dueDate != table.dueDate || info.ISPB != table.ispb ||
			info.IsArrecadacao || info.Type != "" || info.Value != nil || info.HasEffectiveValue != nil {
			t.Errorf("Failing for %v at %v \t Received: %+v, due date %v", table.input, table.reference, *info, dueDate)
		}
	}

	for _, value := range []string{"", "invalid", "00170000010114971860168524522114275860000102656"} {
		if info := boleto.GetInfo(value); info != nil {
			t.Errorf("Failing for %v \t Expected nil | Received: %+v", value, *info)
		}
	}
}

func TestGetInfoArrecadacao(t *testing.T) {
	tests := []struct {
		input             string
		hasEffectiveValue bool
	}{
		{"846100000005246100291102005460339004695895061080", true},
		{"84610000000246100291100054603390069589506108", true},
		{"847900000005246100291102005460339004695895061080", false},
	}
	for _, table := range tests {
		info := boleto.GetInfo(table.input)
		if info == nil {
			t.Errorf("Failing for %v \t Expected non-nil info", table.input)
			continue
		}
		if !info.IsArrecadacao || info.Type != "arrecadacao" || info.BankCode != "" || info.DueDate != nil ||
			info.Segment != 4 || info.AmountCents != 2461 || *info.Value != 24.61 || *info.HasEffectiveValue != table.hasEffectiveValue {
			t.Errorf("Failing for %v \t Received: %+v", table.input, *info)
		}
	}
}
