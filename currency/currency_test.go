package currency_test

import (
	"math"
	"testing"

	"github.com/brazilian-utils/go/currency"
)

var formatTests = []struct {
	input    float64
	expected string
}{
	{1234.56, "R$ 1.234,56"},
	{0, "R$ 0,00"},
	{-9876.54, "-R$ 9.876,54"},
	{1000000.00, "R$ 1.000.000,00"},
	{0.99, "R$ 0,99"},
	{1.00, "R$ 1,00"},
	{123456789.01, "R$ 123.456.789,01"},
	{-0.01, "-R$ 0,01"},
}

func TestFormatCurrency(t *testing.T) {
	for _, table := range formatTests {
		if res := currency.FormatCurrency(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestFormatCurrencyNaN(t *testing.T) {
	if res := currency.FormatCurrency(math.NaN()); res != "" {
		t.Errorf("Expected empty string for NaN, got %v", res)
	}
}

func TestFormatCurrencyInf(t *testing.T) {
	if res := currency.FormatCurrency(math.Inf(1)); res != "" {
		t.Errorf("Expected empty string for +Inf, got %v", res)
	}
}

var convertTests = []struct {
	input    float64
	expected string
}{
	// Examples from the shared brazilian-utils contract (cases/currency.json):
	// all lower case, no commas between groups.
	{1523.45, "mil quinhentos e vinte e três reais e quarenta e cinco centavos"},
	{1.00, "um real"},
	{0.50, "cinquenta centavos"},
	{0.00, "zero reais"},

	// Additional cases
	{0.01, "um centavo"},
	{2.50, "dois reais e cinquenta centavos"},
	{100, "cem reais"},
	{101, "cento e um reais"},
	{1000, "mil reais"},
	{1001, "mil e um reais"},
	{1200, "mil e duzentos reais"},
	{2000, "dois mil reais"},
	{1000000, "um milhão de reais"},
	{2000000, "dois milhões de reais"},
	{1000000000, "um bilhão de reais"},
	{1000000000000, "um trilhão de reais"},
	{-5.25, "menos cinco reais e vinte e cinco centavos"},
	{1500000, "um milhão e quinhentos mil reais"},
	{1000230, "um milhão duzentos e trinta reais"},
	{1.999, "um real e noventa e nove centavos"},
}

func TestConvertRealToText(t *testing.T) {
	for _, table := range convertTests {
		if res := currency.ConvertRealToText(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestConvertRealToTextNaN(t *testing.T) {
	if res := currency.ConvertRealToText(math.NaN()); res != "" {
		t.Errorf("Expected empty string for NaN, got %v", res)
	}
}

func TestConvertRealToTextExceedsMax(t *testing.T) {
	if res := currency.ConvertRealToText(1_000_000_000_000_001); res != "" {
		t.Errorf("Expected empty string for value exceeding max, got %v", res)
	}
}

var formatValueTests = []struct {
	input    interface{}
	expected string
}{
	{1000.01, "1.000,01"},
	{0.01, "0,01"},
	{1.0, "1,00"},
	{1000000.01, "1.000.000,01"},
	{-10.1, "-10,10"},
	{"1234.56", "1.234,56"},
	{"1.234,56", "1.234,56"},
	{"R$ 1.234,56", "1.234,56"},
	{"R$ 1.234", "1.234,00"},
	{"123456", "123.456,00"},
	{"-1234", "-1.234,00"},
	{"abc", "0,00"},
	{"", "0,00"},
	{nil, "0,00"},
	{5, "5,00"},
	{uint8(5), "5,00"},
	{float32(0.5), "0,50"},
	{1.005, "1,01"},
	{0.125, "0,13"},
	{-0.125, "-0,13"},
	{1e21, "1.000.000.000.000.000.000.000,00"},
	{math.NaN(), ""},
	{math.Inf(-1), ""},
	{[]int{1}, ""},
	{struct{}{}, ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatValueTests {
		if res := currency.Format(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var parseTests = []struct {
	input    string
	expected float64
}{
	{"R$ 1.234,56", 1234.56},
	{"R$ 1.234,56.", 1234.56},
	{"R$ 10,00 (dez reais).", 10},
	{"R$ 10,00...", 10},
	{"1234.", 1234},
	{"1.234,", 1234},
	{",50", 0.5},
	{"R$ .", 0},
	{"1234,56", 1234.56},
	{"R$ 0,50", 0.5},
	{"1.000.000,50", 1000000.5},
	{"-1.234,56", -1234.56},
	{"0,00", 0},
	{"1234", 12.34},
	{"", 0},
	{"R$ 1.234", 1234},
	{"R$ 1.000.000", 1000000},
	{"1.059", 1059},
	{"1,234.56", 1234.56},
	{"1.5", 1.5},
	{"1,", 1},
	{",5", 0.5},
	{"R$ -12", -0.12},
	{"1,00-", 1},
	{"-0,00", 0},
	{".", 0},
	{"abc", 0},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := currency.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestParsePrecision(t *testing.T) {
	tests := []struct {
		input     string
		precision int
		expected  float64
	}{
		{"1234", 0, 1234},
		{"1234", 3, 1.234},
		{"1,234", 3, 1.234},
		{"1,234", 2, 1234},
		{"1,5", 0, 1.5},
		{"R$ 150", -1, 150},
	}
	for _, table := range tests {
		opts := currency.ParseCurrencyOptions{Precision: table.precision, HasPrecision: true}
		if res := currency.Parse(table.input, opts); res != table.expected {
			t.Errorf("Failing for %v %+v \t Expected: %v | Received: %v", table.input, opts, table.expected, res)
		}
	}
}

func TestFormatOptions(t *testing.T) {
	tests := []struct {
		input    interface{}
		opts     currency.FormatCurrencyOptions
		expected string
	}{
		{1234.5, currency.FormatCurrencyOptions{Symbol: true}, "R$ 1.234,50"},
		{-10.1, currency.FormatCurrencyOptions{Symbol: true}, "-R$ 10,10"},
		{"-R$ 1,00", currency.FormatCurrencyOptions{Symbol: true}, "-R$ 1,00"},
		{0.5, currency.FormatCurrencyOptions{HasPrecision: true}, "1"},
		{"1,234", currency.FormatCurrencyOptions{Precision: 3, HasPrecision: true}, "1,234"},
		{1.5, currency.FormatCurrencyOptions{Precision: -1, HasPrecision: true}, "2"},
		{1.5, currency.FormatCurrencyOptions{Precision: 21, HasPrecision: true}, "1,50000000000000000000"},
	}
	for _, table := range tests {
		if res := currency.Format(table.input, table.opts); res != table.expected {
			t.Errorf("Failing for %v %+v \t Expected: %v | Received: %v", table.input, table.opts, table.expected, res)
		}
	}
}

// A value that rounds to zero has no sign.
var negativeZeroTests = []struct {
	input    interface{}
	opts     []currency.FormatCurrencyOptions
	expected string
}{
	{-0.001, nil, "0,00"},
	{-0.004, nil, "0,00"},
	{-0.006, nil, "-0,01"},
	{-0.01, nil, "-0,01"},
	{math.Copysign(0, -1), nil, "0,00"},
	{"-0,00", nil, "0,00"},
	{-0.001, []currency.FormatCurrencyOptions{{Symbol: true}}, "R$ 0,00"},
	{-0.4, []currency.FormatCurrencyOptions{{HasPrecision: true}}, "0"},
	{-0.6, []currency.FormatCurrencyOptions{{HasPrecision: true}}, "-1"},
	{-0.001, []currency.FormatCurrencyOptions{{Precision: 3, HasPrecision: true}}, "-0,001"},
	{-1000.0, nil, "-1.000,00"},
}

func TestFormatNegativeZero(t *testing.T) {
	for _, table := range negativeZeroTests {
		if res := currency.Format(table.input, table.opts...); res != table.expected {
			t.Errorf("Failing for %v %+v \t Expected: %v | Received: %v", table.input, table.opts, table.expected, res)
		}
	}
}

var formatCurrencyNegativeZeroTests = []struct {
	input    float64
	expected string
}{
	{-0.001, "R$ 0,00"},
	{-0.006, "-R$ 0,01"},
}

func TestFormatCurrencyNegativeZero(t *testing.T) {
	for _, table := range formatCurrencyNegativeZeroTests {
		if res := currency.FormatCurrency(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var convertNegativeZeroTests = []struct {
	input    float64
	expected string
}{
	{-0.001, "zero reais"},
	{-0.009, "zero reais"},
	{-0.01, "menos um centavo"},
	{0.009999999, "zero reais"},
	{1.15, "um real e quinze centavos"},
	{0.57, "cinquenta e sete centavos"},
	{1.999999999, "um real e noventa e nove centavos"},
	{100000000000000.02, "cem trilhões de reais"},
	{999_999_999_999_999, "novecentos e noventa e nove trilhões novecentos e noventa e nove bilhões novecentos e noventa e nove milhões novecentos e noventa e nove mil novecentos e noventa e nove reais"},
	{1_000_000_000_000_000, ""},
	{-1_000_000_000_000_000, ""},
}

func TestConvertRealToTextLimits(t *testing.T) {
	for _, table := range convertNegativeZeroTests {
		if res := currency.ConvertRealToText(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}
