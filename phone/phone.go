package phone

import (
	"math/rand"
	"regexp"
	"slices"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

// National numbers have the DDD and 8 (landline) or 9 (mobile) digits.
const (
	landlineSize = 10
	mobileSize   = 11
)

// validDDDs are the 67 DDDs (area codes) in use, under the Anatel Plano
// Geral de Códigos Nacionais.
var validDDDs = []string{
	"11", "12", "13", "14", "15", "16", "17", "18", "19",
	"21", "22", "24", "27", "28",
	"31", "32", "33", "34", "35", "37", "38",
	"41", "42", "43", "44", "45", "46", "47", "48", "49",
	"51", "53", "54", "55",
	"61", "62", "63", "64", "65", "66", "67", "68", "69",
	"71", "73", "74", "75", "77", "79",
	"81", "82", "83", "84", "85", "86", "87", "88", "89",
	"91", "92", "93", "94", "95", "96", "97", "98", "99",
}

// Códigos Não Geográficos: one of these prefixes and 7 digits.
var nonGeographicPrefixes = []string{"0300", "0303", "0500", "0800", "0900"}

// Abbreviated service numbers (300X-XXXX and 400X-XXXX): one of these roots
// and 5 digits.
var abbreviatedRoots = []string{"300", "400"}

const (
	nonGeographicSize = 11
	abbreviatedSize   = 8
)

// publicUtilityCodes lists the 3-digit public utility codes (Códigos de
// Acesso de Utilidade Pública) Anatel designates.
var publicUtilityCodes = []string{
	"100", "102", "103", "104", "105", "106", "111", "112", "115", "116",
	"117", "118", "121", "123", "125", "127", "128", "129", "130", "132",
	"133", "134", "135", "136", "138", "141", "142", "145", "146", "147",
	"148", "150", "151", "152", "153", "154", "155", "156", "157", "158",
	"159", "160", "161", "162", "163", "164", "165", "166", "167", "168",
	"174", "180", "181", "185", "188", "190", "191", "192", "193", "194",
	"195", "196", "197", "198", "199",
}

// phoneRegex has the characters a phone number is written with.
var phoneRegex = regexp.MustCompile(`^[\d` + helpers.Whitespace + `()+./\-]*$`)

var explicitCountryCodeRegex = regexp.MustCompile(`^[` + helpers.Whitespace + `]*(?:\+|00)[` + helpers.Whitespace + `]*55`)

// stripExplicitCountryCode returns the digits of a phone without the country
// code, when it is written as +55 or 0055.
func stripExplicitCountryCode(value string) string {
	return helpers.OnlyNumbers(value[len(explicitCountryCodeRegex.FindString(value)):])
}

// nationalDigits returns the digits of a phone without the country code. One
// that is not explicit is only removed when a DDD and a number are left, so
// that the DDD 55 is not mistaken for it.
func nationalDigits(value string) string {
	digits := helpers.OnlyNumbers(value)
	if stripped := stripExplicitCountryCode(value); stripped != digits {
		return stripped
	}
	for _, code := range []string{"0055", "55"} {
		national, found := strings.CutPrefix(digits, code)
		if found && (len(national) == landlineSize || len(national) == mobileSize) {
			return national
		}
	}
	return digits
}

// serviceDigits is nationalDigits for a service number: when the national
// digits are not one, only an explicit country code is removed.
func serviceDigits(value string) string {
	if national := nationalDigits(value); isService(national) {
		return national
	}
	return stripExplicitCountryCode(value)
}

func hasPrefix(digits string, prefixes []string) bool {
	return slices.ContainsFunc(prefixes, func(prefix string) bool {
		return strings.HasPrefix(digits, prefix)
	})
}

func isService(digits string) bool {
	switch len(digits) {
	case nonGeographicSize:
		return hasPrefix(digits, nonGeographicPrefixes)
	case abbreviatedSize:
		return hasPrefix(digits, abbreviatedRoots)
	default:
		return slices.Contains(publicUtilityCodes, digits)
	}
}

// IsValidOptions controls IsValid.
type IsValidOptions struct {
	// Kinds narrows or widens the accepted kinds: any of "mobile",
	// "landline", "service". Defaults to ["mobile", "landline"]. An empty
	// (but non-nil) slice rejects everything.
	Kinds []string
	// MobileVersion picks the numbering rule used for a mobile number
	// (see IsValidMobileOptions).
	MobileVersion int
}

// IsValid validates a Brazilian phone number: mobile or landline by
// default. A country code (+55, 0055 or a bare 55) is accepted and
// removed first.
func IsValid(value string, opts ...IsValidOptions) bool {
	kinds := []string{"mobile", "landline"}
	version := 0
	if len(opts) > 0 {
		if opts[0].Kinds != nil {
			kinds = opts[0].Kinds
		}
		version = opts[0].MobileVersion
	}

	return slices.Contains(kinds, "service") && IsValidService(value) ||
		slices.Contains(kinds, "landline") && IsValidLandline(value) ||
		slices.Contains(kinds, "mobile") && IsValidMobile(value, IsValidMobileOptions{Version: version})
}

// IsValidMobileOptions controls IsValidMobile.
type IsValidMobileOptions struct {
	// Version picks the numbering rule: 1 (default) accepts any number
	// that starts with 7, 8 or 9 after the DDD; 2 follows Resolução Anatel
	// nº 749/2022 and rejects the 700 (satellite) series.
	Version int
}

// IsValidMobile validates a mobile number: a DDD in use plus 9 digits. A
// country code is accepted and removed first.
func IsValidMobile(value string, opts ...IsValidMobileOptions) bool {
	digits := nationalDigits(value)
	if !phoneRegex.MatchString(value) || len(digits) != mobileSize || !slices.Contains(validDDDs, digits[:2]) {
		return false
	}
	number := digits[2:]
	if number[0] < '7' {
		return false
	}
	return len(opts) == 0 || opts[0].Version < 2 || !strings.HasPrefix(number, "700")
}

// IsValidLandline validates a landline number: a DDD in use plus 8 digits,
// the first from 2 to 6 (Resolução Anatel nº 749/2022, art. 11, I, "a"). A
// country code is accepted and removed first.
func IsValidLandline(value string) bool {
	digits := nationalDigits(value)
	return phoneRegex.MatchString(value) &&
		len(digits) == landlineSize &&
		slices.Contains(validDDDs, digits[:2]) &&
		digits[2] >= '2' && digits[2] <= '6'
}

// IsValidService validates a Brazilian service number, dialed without a
// DDD: the Código Não Geográfico (0300/0303/0500/0800/0900 + 7 digits),
// the abbreviated 300X/400X form (8 digits), or a 3-digit public utility
// code. A country code is accepted and removed first.
func IsValidService(value string) bool {
	return phoneRegex.MatchString(value) && isService(serviceDigits(value))
}

// FormatOptions controls Format.
type FormatOptions struct {
	// Mask picks the display pattern:
	//   - "sn" (default): the number without the DDD, "98888-7777";
	//   - "nanp": with the DDD, "(11) 98888-7777";
	//   - "e164": "+5511988887777";
	//   - "international": "+55 11 98888-7777";
	//   - "service": a service number, "0800 123 4567" or "4004-1234";
	//   - "auto": chosen from the structure of the number;
	//   - "ddd": "(11)98888-7777", only for a complete number. Only this
	//     library has it; prefer "nanp".
	//
	// "e164" and "international" write a service number as "service" does,
	// since it is not dialed from abroad.
	Mask string
	// Obfuscate replaces the digits of the subscriber with '*', except the
	// last 2: "(11) *****-**77".
	Obfuscate bool
}

// Format formats a phone number, a string or a non-negative integer,
// according to Brazilian patterns, as far as its digits go. Without options,
// or with an unknown mask, the pattern is the number without the DDD.
func Format(value interface{}, opts ...FormatOptions) string {
	raw, ok := helpers.LookupString(value)
	if !ok {
		return ""
	}
	var o FormatOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	national := nationalDigits(raw)
	service := serviceDigits(raw)
	mask := o.Mask
	if mask == "auto" {
		mask = autoMask(raw, national, service)
	}

	switch mask {
	case "service":
		return formatService(service, o.Obfuscate)
	case "e164", "international":
		if isService(service) {
			return formatService(service, o.Obfuscate)
		}
		if national == "" {
			return ""
		}
		if mask == "e164" {
			return "+55" + applyMask(national, byKind(national, "00########", "00#########"), o.Obfuscate)
		}
		return "+55 " + applyMask(national, byKind(national, "00 ####-####", "00 #####-####"), o.Obfuscate)
	case "ddd":
		digits := Parse(raw)
		if len(digits) != landlineSize && len(digits) != mobileSize {
			return ""
		}
		return applyMask(digits, byKind(digits, "(00)####-####", "(00)#####-####"), o.Obfuscate)
	case "nanp":
		typed := stripExplicitCountryCode(raw)
		if len(typed) == landlineSize {
			return applyMask(typed, "(00) ####-####", o.Obfuscate)
		}
		return applyMask(typed, "(00) #####-####", o.Obfuscate)
	default:
		return applyMask(stripExplicitCountryCode(raw), "#####-####", o.Obfuscate)
	}
}

func autoMask(value, national, service string) string {
	digits := helpers.OnlyNumbers(value)
	switch {
	case isService(service):
		return "service"
	case national != digits:
		return "international"
	case len(digits) > len("988887777"):
		return "nanp"
	default:
		return "sn"
	}
}

func formatService(digits string, obfuscate bool) string {
	switch {
	case hasPrefix(digits, nonGeographicPrefixes):
		return applyMask(digits, "0000 ### ####", obfuscate)
	case hasPrefix(digits, abbreviatedRoots):
		return applyMask(digits, "0000-####", obfuscate)
	case obfuscate && !isService(digits):
		return strings.Repeat("*", len(digits))
	default:
		return digits
	}
}

func byKind(national, landline, mobile string) string {
	if len(national) > landlineSize {
		return mobile
	}
	return landline
}

// applyMask writes the digits over a pattern where '0' and '#' are slots, as
// far as they go. To obfuscate is to write '*' over every '#' but the last 2
// of the pattern.
func applyMask(digits, pattern string, obfuscate bool) string {
	if obfuscate {
		hidden := strings.Count(pattern, "#") - 2
		pattern = strings.Replace(pattern, "#", "*", hidden)
	}
	var b strings.Builder
	for _, slot := range pattern {
		if digits == "" {
			break
		}
		switch slot {
		case '0', '#':
			b.WriteByte(digits[0])
			digits = digits[1:]
		case '*':
			b.WriteByte('*')
			digits = digits[1:]
		default:
			b.WriteRune(slot)
		}
	}
	return b.String()
}

// RemoveSymbols removes common symbols from a phone number string: ()+-  and spaces.
func RemoveSymbols(phoneNumber string) string {
	r := strings.NewReplacer("(", "", ")", "", "-", "", "+", "", " ", "")
	return r.Replace(phoneNumber)
}

// RemoveInternationalDialingCode removes the Brazilian country code ("+55",
// "0055" or "55") from a phone number if present and the number is long
// enough. Unlike a plain digit-strip, this also drops a leading "+" instead
// of leaving it behind.
func RemoveInternationalDialingCode(phoneNumber string) string {
	cleaned := strings.ReplaceAll(phoneNumber, " ", "")
	digits := strings.TrimPrefix(cleaned, "+")

	switch {
	case strings.HasPrefix(digits, "0055") && len(digits) > 13:
		return digits[4:]
	case strings.HasPrefix(digits, "55") && len(digits) > 11:
		return digits[2:]
	}

	return phoneNumber
}

// Parse removes phone formatting from a string or a non-negative integer and
// keeps only digits, capped to 11 digits. The country code goes first: always
// when written as +55 or 0055, otherwise only when 10 or 11 digits are left,
// so a DDD of 55 is not mistaken for it.
func Parse(value interface{}) string {
	raw, ok := helpers.LookupString(value)
	if !ok {
		return ""
	}
	digits := nationalDigits(raw)
	return digits[:min(len(digits), mobileSize)]
}

// Generate generates a random valid Brazilian phone number: "mobile",
// "landline" or "service". Without a type, or with any other, it is a mobile
// or a landline at random.
func Generate(phoneType ...string) string {
	kind := ""
	if len(phoneType) > 0 {
		kind = phoneType[0]
	}
	if kind == "service" {
		if rand.Intn(2) == 0 {
			return pickRandom(nonGeographicPrefixes) + randomDigits(7)
		}
		return pickRandom(abbreviatedRoots) + randomDigits(5)
	}

	ddd := pickRandom(validDDDs)
	if kind == "landline" || kind != "mobile" && rand.Intn(2) == 0 {
		// 6 is left out: Resolução Anatel nº 777/2025 retires it in 2027.
		return ddd + pickRandom([]string{"2", "3", "4", "5"}) + randomDigits(7)
	}
	return ddd + "9" + randomDigits(8)
}

func pickRandom(options []string) string {
	return options[rand.Intn(len(options))]
}

func randomDigits(size int) string {
	digits := make([]byte, size)
	for i := range digits {
		digits[i] = byte('0' + rand.Intn(10))
	}
	return string(digits)
}
