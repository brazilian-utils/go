package currency

import (
	"math"
	"math/big"
	"reflect"
	"strconv"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

const (
	defaultPrecision = 2
	maxPrecision     = 20
)

// FormatCurrencyOptions controls currency.Format.
type FormatCurrencyOptions struct {
	// Precision sets the number of decimal places (default 2, clamped 0-20).
	Precision int
	// HasPrecision distinguishes an explicit Precision: 0 from "unset".
	HasPrecision bool
	// Symbol prepends "R$ " to the result when true.
	Symbol bool
}

// FormatCurrency formats a float64 value as Brazilian currency "R$ X.XXX,XX".
// Returns empty string for NaN or Inf values.
//
// Deprecated: kept for backward compatibility; prefer Format.
func FormatCurrency(value float64) string {
	return formatFloat(value, defaultPrecision, true)
}

// Format formats a value (string or number of any type) in the BRL pattern
// "1.234,56". A string is read as Parse reads it, except that a value without
// any separator is whole units ("1234" gives "1.234,00"); nil is 0. Halves are
// rounded away from zero. Returns an empty string for a value that is not
// finite or not a number.
func Format(value interface{}, opts ...FormatCurrencyOptions) string {
	precision := defaultPrecision
	symbol := false
	if len(opts) > 0 {
		symbol = opts[0].Symbol
		if opts[0].HasPrecision {
			precision = clampPrecision(opts[0].Precision)
		}
	}

	var f float64
	if s, ok := value.(string); ok {
		f = parseDecimal(s, 0, max(defaultPrecision, precision))
	} else if value != nil {
		v := reflect.ValueOf(value)
		switch {
		case v.CanInt():
			f = float64(v.Int())
		case v.CanUint():
			f = float64(v.Uint())
		case v.CanFloat():
			f = v.Float()
		default:
			return ""
		}
	}
	return formatFloat(f, precision, symbol)
}

func clampPrecision(precision int) int {
	return min(max(precision, 0), maxPrecision)
}

func formatFloat(value float64, precision int, symbol bool) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return ""
	}

	// Round the number as it is written (1.005 is 1.01), not its binary value.
	written, _ := new(big.Rat).SetString(shortest(math.Abs(value)))
	s := written.FloatString(precision)
	intPart, decPart, _ := strings.Cut(s, ".")

	var buf strings.Builder
	// A value that rounds to zero has no sign.
	if value < 0 && strings.ContainsAny(s, "123456789") {
		buf.WriteByte('-')
	}
	if symbol {
		buf.WriteString("R$ ")
	}
	// Insert thousand separators (dots in Brazilian format)
	for i, c := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			buf.WriteByte('.')
		}
		buf.WriteRune(c)
	}
	if decPart != "" {
		buf.WriteString("," + decPart)
	}
	return buf.String()
}

// shortest writes a number with the fewest digits that read back as it.
func shortest(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// ParseCurrencyOptions controls currency.Parse.
type ParseCurrencyOptions struct {
	// Precision is the max number of decimal digits considered (default 2).
	Precision int
	// HasPrecision distinguishes an explicit Precision: 0 from "unset".
	HasPrecision bool
}

// Parse parses a BRL amount string (e.g. "R$ 1.234,56") into a float64.
//
// The last '.' or ',' is the decimal separator when at most 2 digits (or
// precision, if greater) follow it; any other is a thousands separator, so
// "1.234" is 1234. A value with no separator is read as cents (divided by
// 10^precision). A '-' before the first digit makes the amount negative.
// Returns 0 for a string without digits.
func Parse(value string, opts ...ParseCurrencyOptions) float64 {
	precision := defaultPrecision
	if len(opts) > 0 && opts[0].HasPrecision {
		precision = clampPrecision(opts[0].Precision)
	}
	return parseDecimal(value, precision, max(defaultPrecision, precision))
}

// parseDecimal reads a decimal number in the Brazilian or in the American
// notation. A number without separators counts minor units (cents when
// minorUnits is 2). Punctuation after the last digit, as the end of a
// sentence, is not a decimal separator.
func parseDecimal(value string, minorUnits, maxFractionDigits int) float64 {
	var number strings.Builder
	negative := false
	for _, r := range value {
		switch {
		case r >= '0' && r <= '9', r == '.', r == ',':
			number.WriteRune(r)
		case r == '-' && !strings.ContainsAny(number.String(), "0123456789"):
			negative = true
		}
	}

	digits := strings.TrimRight(number.String(), ".,")
	hasSeparator := strings.ContainsAny(number.String(), ".,")
	fraction := ""
	separator := strings.LastIndexAny(digits, ".,")
	if separator >= 0 && len(digits)-separator-1 <= maxFractionDigits {
		digits, fraction = digits[:separator], digits[separator+1:]
	}
	digits = strings.NewReplacer(".", "", ",", "").Replace(digits)
	if digits == "" && fraction == "" {
		return 0
	}

	// Out of range gives +Inf, the only possible error.
	result, _ := strconv.ParseFloat(digits+"."+fraction, 64)
	if !hasSeparator {
		result /= math.Pow10(minorUnits)
	}
	if negative && result != 0 {
		return -result
	}
	return result
}

// ConvertRealToText converts a monetary value in Brazilian Reais to its
// Portuguese text representation. Values are truncated to 2 decimal places.
// Above 90 trillion a float64 does not hold cents, so they are left out.
// Returns empty string for NaN, Inf, or values from 1 quadrillion on.
func ConvertRealToText(value float64) string {
	abs := math.Abs(value)
	if math.IsNaN(value) || abs >= 1_000_000_000_000_000 {
		return ""
	}
	negative := value < 0

	// Take the cents from the number as it is written, since a multiplication
	// by 100 is not exact.
	whole, fraction, _ := strings.Cut(shortest(abs), ".")
	reais, _ := strconv.ParseInt(whole, 10, 64)
	centavos := 0
	if abs*100 <= helpers.MaxSafeInteger {
		centavos, _ = strconv.Atoi((fraction + "00")[:2])
	}

	var parts []string

	if reais > 0 {
		reaisText := numberToPortuguese(reais)
		currencyWord := "reais"
		if reais == 1 {
			currencyWord = "real"
		}
		connector := ""
		if strings.HasSuffix(reaisText, "lhão") || strings.HasSuffix(reaisText, "lhões") {
			connector = "de "
		}
		parts = append(parts, reaisText+" "+connector+currencyWord)
	}

	if centavos > 0 {
		centavosText := numberToPortuguese(int64(centavos))
		centavoWord := "centavos"
		if centavos == 1 {
			centavoWord = "centavo"
		}
		if reais > 0 {
			parts = append(parts, "e "+centavosText+" "+centavoWord)
		} else {
			parts = append(parts, centavosText+" "+centavoWord)
		}
	}

	if reais == 0 && centavos == 0 {
		// A value truncated to zero has no sign.
		negative = false
		parts = append(parts, "zero reais")
	}

	result := strings.Join(parts, " ")
	if negative {
		result = "menos " + result
	}

	return result
}
