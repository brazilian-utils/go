package cnpj_test

import (
	"math"
	"math/rand"
	"regexp"
	"strings"
	"testing"

	"github.com/brazilian-utils/go/cnpj"
)

func TestFormatNullish(t *testing.T) {
	if res := cnpj.Format(nil); res != "" {
		t.Errorf("Expected empty for nil, got %q", res)
	}
	if res := cnpj.Format(nil, cnpj.FormatOptions{Pad: true}); res != "" {
		t.Errorf("Expected empty for nil with pad, got %q", res)
	}
}

func TestFormatWithMask(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"", ""},
		{"4", "4"},
		{"46", "46"},
		{"468", "46.8"},
		{"4684", "46.84"},
		{"46843", "46.843"},
		{"468434", "46.843.4"},
		{"4684348", "46.843.48"},
		{"46843485", "46.843.485"},
		{"468434850", "46.843.485/0"},
		{"4684348500", "46.843.485/00"},
		{"46843485000", "46.843.485/000"},
		{"468434850001", "46.843.485/0001"},
		{"4684348500018", "46.843.485/0001-8"},
		{"46843485000186", "46.843.485/0001-86"},
	}
	for _, c := range cases {
		if res := cnpj.Format(c.input); res != c.expected {
			t.Errorf("Format(%q) = %q, want %q", c.input, res, c.expected)
		}
	}
}

func TestFormatNumberWithMask(t *testing.T) {
	cases := []struct {
		input    int64
		expected string
	}{
		{4, "4"},
		{46, "46"},
		{468, "46.8"},
		{4684, "46.84"},
		{46843, "46.843"},
		{468434, "46.843.4"},
		{4684348, "46.843.48"},
		{46843485, "46.843.485"},
		{468434850, "46.843.485/0"},
		{4684348500, "46.843.485/00"},
		{46843485000, "46.843.485/000"},
		{468434850001, "46.843.485/0001"},
		{4684348500018, "46.843.485/0001-8"},
		{46843485000186, "46.843.485/0001-86"},
	}
	for _, c := range cases {
		if res := cnpj.Format(c.input); res != c.expected {
			t.Errorf("Format(%d) = %q, want %q", c.input, res, c.expected)
		}
	}
}

func TestFormatWithPad(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"4", "00.000.000/0000-04"},
		{"46", "00.000.000/0000-46"},
		{"468", "00.000.000/0004-68"},
		{"4684", "00.000.000/0046-84"},
		{"46843", "00.000.000/0468-43"},
		{"468434", "00.000.000/4684-34"},
		{"4684348", "00.000.004/6843-48"},
		{"46843485", "00.000.046/8434-85"},
		{"468434850", "00.000.468/4348-50"},
		{"4684348500", "00.004.684/3485-00"},
		{"46843485000", "00.046.843/4850-00"},
		{"468434850001", "00.468.434/8500-01"},
		{"4684348500018", "04.684.348/5000-18"},
		{"46843485000186", "46.843.485/0001-86"},
	}
	for _, c := range cases {
		if res := cnpj.Format(c.input, cnpj.FormatOptions{Pad: true}); res != c.expected {
			t.Errorf("Format(%q, pad) = %q, want %q", c.input, res, c.expected)
		}
	}
}

func TestFormatNumberWithPad(t *testing.T) {
	cases := []struct {
		input    int64
		expected string
	}{
		{4, "00.000.000/0000-04"},
		{46, "00.000.000/0000-46"},
		{468, "00.000.000/0004-68"},
		{4684, "00.000.000/0046-84"},
		{46843, "00.000.000/0468-43"},
		{468434, "00.000.000/4684-34"},
		{4684348, "00.000.004/6843-48"},
		{46843485, "00.000.046/8434-85"},
		{468434850, "00.000.468/4348-50"},
		{4684348500, "00.004.684/3485-00"},
		{46843485000, "00.046.843/4850-00"},
		{468434850001, "00.468.434/8500-01"},
		{4684348500018, "04.684.348/5000-18"},
		{46843485000186, "46.843.485/0001-86"},
	}
	for _, c := range cases {
		if res := cnpj.Format(c.input, cnpj.FormatOptions{Pad: true}); res != c.expected {
			t.Errorf("Format(%d, pad) = %q, want %q", c.input, res, c.expected)
		}
	}
}

func TestFormatDoesNotExceedLength(t *testing.T) {
	if res := cnpj.Format("468434850001860000000000"); res != "46.843.485/0001-86" {
		t.Errorf("got %q, want %q", res, "46.843.485/0001-86")
	}
}

func TestFormatRemovesNonNumeric(t *testing.T) {
	if res := cnpj.Format("46.?ABC843.485/0001-86abc"); res != "46.843.485/0001-86" {
		t.Errorf("got %q, want %q", res, "46.843.485/0001-86")
	}
}

func TestFormatAlphanumericVersion2(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"", ""},
		{"Q", "Q"},
		{"Q0", "Q0"},
		{"Q0S", "Q0.S"},
		{"Q0SL", "Q0.SL"},
		{"Q0SLF", "Q0.SLF"},
		{"Q0SLFM", "Q0.SLF.M"},
		{"Q0SLFMB", "Q0.SLF.MB"},
		{"Q0SLFMBD", "Q0.SLF.MBD"},
		{"Q0SLFMBD7", "Q0.SLF.MBD/7"},
		{"Q0SLFMBD7V", "Q0.SLF.MBD/7V"},
		{"Q0SLFMBD7VX", "Q0.SLF.MBD/7VX"},
		{"Q0SLFMBD7VX4", "Q0.SLF.MBD/7VX4"},
		{"Q0SLFMBD7VX43", "Q0.SLF.MBD/7VX4-3"},
		{"q0SLFMBD7VX439", "Q0.SLF.MBD/7VX4-39"},
	}
	for _, c := range cases {
		if res := cnpj.Format(c.input, cnpj.FormatOptions{Version: 2}); res != c.expected {
			t.Errorf("Format(%q, v2) = %q, want %q", c.input, res, c.expected)
		}
	}
}

func TestFormatVersion2Uppercases(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"q0slfmbd7vx439", "Q0.SLF.MBD/7VX4-39"},
		{"12abc34501de35", "12.ABC.345/01DE-35"},
	}
	for _, c := range cases {
		if res := cnpj.Format(c.input, cnpj.FormatOptions{Version: 2}); res != c.expected {
			t.Errorf("Format(%q, v2) = %q, want %q", c.input, res, c.expected)
		}
	}
}

func TestFormatVersion2RemovesNonAlphanumeric(t *testing.T) {
	if res := cnpj.Format("46.?ABC843.485/0001-86abc", cnpj.FormatOptions{Version: 2}); res != "46.ABC.843/4850-00" {
		t.Errorf("got %q, want %q", res, "46.ABC.843/4850-00")
	}
}

func TestFormatVersion2AllowsAllAlphabetLetters(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"12ABC34501DE35", "12.ABC.345/01DE-35"},
		{"12.ABC.345/01DE-35", "12.ABC.345/01DE-35"},
		{"12OUT345000199", "12.OUT.345/0001-99"},
	}
	for _, c := range cases {
		if res := cnpj.Format(c.input, cnpj.FormatOptions{Version: 2}); res != c.expected {
			t.Errorf("Format(%q, v2) = %q, want %q", c.input, res, c.expected)
		}
	}
}

func TestFormatObfuscate(t *testing.T) {
	if res := cnpj.Format("46843485000186", cnpj.FormatOptions{Obfuscate: true}); res != "**.843.485/0001-**" {
		t.Errorf("got %q, want %q", res, "**.843.485/0001-**")
	}
	if res := cnpj.Format(int64(46843485000186), cnpj.FormatOptions{Obfuscate: true}); res != "**.843.485/0001-**" {
		t.Errorf("got %q, want %q", res, "**.843.485/0001-**")
	}
}

func TestFormatPadBeforeObfuscate(t *testing.T) {
	if res := cnpj.Format("4", cnpj.FormatOptions{Pad: true, Obfuscate: true}); res != "**.000.000/0000-**" {
		t.Errorf("got %q, want %q", res, "**.000.000/0000-**")
	}
}

func TestFormatObfuscateVersion2(t *testing.T) {
	if res := cnpj.Format("q0SLFMBD7VX439", cnpj.FormatOptions{Version: 2, Obfuscate: true}); res != "**.SLF.MBD/7VX4-**" {
		t.Errorf("got %q, want %q", res, "**.SLF.MBD/7VX4-**")
	}
}

func TestFormatObfuscateFalseOrAbsent(t *testing.T) {
	if res := cnpj.Format("46843485000186", cnpj.FormatOptions{Obfuscate: false}); res != "46.843.485/0001-86" {
		t.Errorf("got %q, want %q", res, "46.843.485/0001-86")
	}
	if res := cnpj.Format("46843485000186"); res != "46.843.485/0001-86" {
		t.Errorf("got %q, want %q", res, "46.843.485/0001-86")
	}
	if res := cnpj.Format("q0SLFMBD7VX439", cnpj.FormatOptions{Version: 2, Obfuscate: false}); res != "Q0.SLF.MBD/7VX4-39" {
		t.Errorf("got %q, want %q", res, "Q0.SLF.MBD/7VX4-39")
	}
}

func TestFormatPadWithoutDigits(t *testing.T) {
	if res := cnpj.Format("", cnpj.FormatOptions{Pad: true}); res != "" {
		t.Errorf("got %q, want empty", res)
	}
	if res := cnpj.Format("abc", cnpj.FormatOptions{Pad: true}); res != "" {
		t.Errorf("got %q, want empty", res)
	}
}

func TestFormatInvalidNumbers(t *testing.T) {
	cases := []interface{}{
		-11222333000181,
		-1,
		1.5,
		int64(1 << 53),
		math.MaxFloat64,
		1e21,
		math.NaN(),
		math.Inf(1),
		math.Inf(-1),
	}
	for _, input := range cases {
		if res := cnpj.Format(input); res != "" {
			t.Errorf("Format(%v) = %q, want empty", input, res)
		}
	}
	if res := cnpj.Format(-11222333000181, cnpj.FormatOptions{Pad: true}); res != "" {
		t.Errorf("Format(negative, pad) = %q, want empty", res)
	}
}

func TestFormatRoundTrip(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 200; i++ {
		n := r.Intn(15) // 0..14 digits
		var b strings.Builder
		for j := 0; j < n; j++ {
			b.WriteByte(byte('0' + r.Intn(10)))
		}
		value := b.String()
		if got := cnpj.Parse(cnpj.Format(value)); got != value {
			t.Fatalf("round-trip failed for %q: formatted=%q parsed=%q", value, cnpj.Format(value), got)
		}
	}
}

func TestFormatFullCnpjMaskShape(t *testing.T) {
	numeric := regexp.MustCompile(`^\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}$`)
	obfuscated := regexp.MustCompile(`^\*{2}\.\d{3}\.\d{3}/\d{4}-\*{2}$`)
	r := rand.New(rand.NewSource(2))
	for i := 0; i < 100; i++ {
		value := randomDigits(r, 14)
		formatted := cnpj.Format(value)
		masked := cnpj.Format(value, cnpj.FormatOptions{Obfuscate: true})
		if !numeric.MatchString(formatted) {
			t.Fatalf("Format(%q) = %q, want numeric mask shape", value, formatted)
		}
		if !obfuscated.MatchString(masked) {
			t.Fatalf("Format(%q, obfuscate) = %q, want obfuscated mask shape", value, masked)
		}
	}
}

func TestFormatAlphanumericRoundTrip(t *testing.T) {
	shape := regexp.MustCompile(`^[\dA-Z]{2}\.[\dA-Z]{3}\.[\dA-Z]{3}/[\dA-Z]{4}-[\dA-Z]{2}$`)
	r := rand.New(rand.NewSource(3))
	for i := 0; i < 100; i++ {
		value := randomAlnum(r, 14)
		formatted := cnpj.Format(strings.ToLower(value), cnpj.FormatOptions{Version: 2})
		if !shape.MatchString(formatted) {
			t.Fatalf("Format(%q, v2) = %q, want alphanumeric mask shape", value, formatted)
		}
		if got := cnpj.Parse(formatted, cnpj.ParseOptions{Version: 2}); got != value {
			t.Fatalf("parse round-trip failed for %q: formatted=%q parsed=%q", value, formatted, got)
		}
	}
}

func TestFormatPadsToLength(t *testing.T) {
	r := rand.New(rand.NewSource(4))
	for i := 0; i < 200; i++ {
		n := r.Intn(15)
		value := randomDigits(r, n)
		formatted := cnpj.Format(value, cnpj.FormatOptions{Pad: true})
		parsed := cnpj.Parse(formatted)
		if value == "" {
			if formatted != "" || parsed != "" {
				t.Fatalf("empty input with pad should stay empty, got format=%q parse=%q", formatted, parsed)
			}
			continue
		}
		expected := strings.Repeat("0", 14-len(value)) + value
		if parsed != expected {
			t.Fatalf("pad for %q: parsed=%q want %q", value, parsed, expected)
		}
	}
}

func TestFormatAlwaysReturnsString(t *testing.T) {
	inputs := []interface{}{
		nil, "", "abc", "46843485000186", 46, -1, 1.5, math.NaN(), math.Inf(1),
		struct{}{}, []byte("123"), true, false,
	}
	for _, input := range inputs {
		res := cnpj.Format(input)
		// just ensure it returns without panic; type is always string in Go
		_ = res
	}
}

func TestRemoveSymbols(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"10799163989271", "10799163989271"},
		{"10.799.163/9892-71", "10799163989271"},
		{"", ""},
		{"   ", "   "},
		{"abc", "abc"},
	}
	for _, c := range cases {
		if res := cnpj.RemoveSymbols(c.input); res != c.expected {
			t.Errorf("RemoveSymbols(%q) = %q, want %q", c.input, res, c.expected)
		}
	}
}

func TestParse(t *testing.T) {
	cases := []struct {
		input    interface{}
		opts     []cnpj.ParseOptions
		expected string
	}{
		{"46.843.485/0001-86", nil, "46843485000186"},
		{"46843485000186", nil, "46843485000186"},
		{"46.?ABC843.485/0001-86abc", nil, "46843485000186"},
		{"", nil, ""},
		{"46843485000186123", nil, "46843485000186"},
		{"q0SLFMBD7VX439", []cnpj.ParseOptions{{Version: 2}}, "Q0SLFMBD7VX439"},
		{"12.ABC.345/01DE-35", []cnpj.ParseOptions{{Version: 2}}, "12ABC34501DE35"},
		{int64(46843485000186), nil, "46843485000186"},
		{-1, nil, ""},
	}
	for _, c := range cases {
		var res string
		if len(c.opts) > 0 {
			res = cnpj.Parse(c.input, c.opts...)
		} else {
			res = cnpj.Parse(c.input)
		}
		if res != c.expected {
			t.Errorf("Parse(%v) = %q, want %q", c.input, res, c.expected)
		}
	}
}

func randomDigits(r *rand.Rand, n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteByte(byte('0' + r.Intn(10)))
	}
	return b.String()
}

func randomAlnum(r *rand.Rand, n int) string {
	const chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteByte(chars[r.Intn(len(chars))])
	}
	return b.String()
}
