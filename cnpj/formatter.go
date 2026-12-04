package cnpj

import (
	"strconv"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

// Format pattern slots: "00.000.000/0000-00"
const pattern = "00.000.000/0000-00"

// Obfuscated pattern (library convention): hides the first 2 characters
// and the 2 check digits, e.g. "**.345.678/0001-**".
const obfuscatedPattern = "**.000.000/0000-**"

// Number.MAX_SAFE_INTEGER from JavaScript; numbers beyond this are rejected
// the same way formatCnpj rejects them via isLookupCode.
const maxSafeInteger = 9007199254740991

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros up to the number of slots in the
	// pattern (default: false).
	Pad bool
	// Version selects how the value is sanitized: 1 (default) keeps digits
	// only; 2 keeps alphanumeric characters (A-Z, 0-9) and upper-cases
	// letters. Any other value is read as 1.
	Version int
	// Obfuscate hides the first 2 characters and the 2 check digits with
	// '*'. Default false.
	Obfuscate bool
}

// Format formats a CNPJ according to the given options.
//
// Accepts a string or a non-negative integer within JavaScript's safe
// integer range; any other type (and negative or unsafe integers) yields
// an empty string. Masks as far as the sanitized characters go.
//
// With Version 2, letters in the 12 base positions are kept (and
// upper-cased); the default Version 1 keeps digits only. With Pad, the
// value is left-padded with zeros to 14 slots. With Obfuscate, the first
// 2 characters and the 2 check digits are replaced with '*'.
func Format(value interface{}, opts ...FormatOptions) string {
	raw, ok := lookupRaw(value)
	if !ok {
		return ""
	}

	var o FormatOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	sanitized := sanitizeCnpj(raw, o.Version)
	if sanitized == "" {
		return ""
	}

	p := pattern
	if o.Obfuscate {
		p = obfuscatedPattern
	}

	if o.Pad {
		slots := slotCount(p)
		if len(sanitized) < slots {
			sanitized = strings.Repeat("0", slots-len(sanitized)) + sanitized
		}
	}

	return applyPattern(sanitized, p)
}

// RemoveSymbols removes the CNPJ formatting symbols ('.', '-', '/'),
// keeping everything else (letters, spaces, ...) unchanged.
func RemoveSymbols(value string) string {
	r := strings.NewReplacer(".", "", "-", "", "/", "")
	return r.Replace(value)
}

// ParseOptions controls Parse.
type ParseOptions struct {
	// Version selects how the value is sanitized: 1 (default) keeps digits
	// only; 2 keeps alphanumeric characters (A-Z, 0-9) and upper-cases
	// letters. Any other value is read as 1.
	Version int
}

// Parse removes CNPJ formatting and returns the normalized value, capped
// to 14 characters. With Version 2, letters are kept (and upper-cased);
// the default Version 1 keeps digits only.
func Parse(value interface{}, opts ...ParseOptions) string {
	raw, ok := lookupRaw(value)
	if !ok {
		return ""
	}

	version := 1
	if len(opts) > 0 {
		version = opts[0].Version
	}

	sanitized := sanitizeCnpj(raw, version)
	if len(sanitized) > cnpjSize {
		sanitized = sanitized[:cnpjSize]
	}
	return sanitized
}

// lookupRaw mirrors isLookupCode + toStringSafe: only strings and
// non-negative safe integers are accepted.
func lookupRaw(value interface{}) (string, bool) {
	switch v := value.(type) {
	case string:
		return v, true
	case int:
		if v < 0 || int64(v) > maxSafeInteger {
			return "", false
		}
		return strconv.Itoa(v), true
	case int64:
		if v < 0 || v > maxSafeInteger {
			return "", false
		}
		return strconv.FormatInt(v, 10), true
	case uint:
		if uint64(v) > uint64(maxSafeInteger) {
			return "", false
		}
		return strconv.FormatUint(uint64(v), 10), true
	case uint64:
		if v > uint64(maxSafeInteger) {
			return "", false
		}
		return strconv.FormatUint(v, 10), true
	default:
		return "", false
	}
}

// sanitizeCnpj mirrors sanitizeCnpj from brazilian-utils: version 2 keeps
// ASCII alphanumeric characters upper-cased; otherwise digits only.
func sanitizeCnpj(value string, version int) string {
	if version == 2 {
		var b strings.Builder
		for i := 0; i < len(value); i++ {
			c := value[i]
			switch {
			case c >= '0' && c <= '9':
				b.WriteByte(c)
			case c >= 'A' && c <= 'Z':
				b.WriteByte(c)
			case c >= 'a' && c <= 'z':
				b.WriteByte(c - ('a' - 'A'))
			}
		}
		return b.String()
	}
	return helpers.OnlyNumbers(value)
}

func slotCount(pattern string) int {
	n := 0
	for _, r := range pattern {
		if r == '0' || r == '*' {
			n++
		}
	}
	return n
}

// applyPattern overlays value characters onto pattern slots ('0' or '*').
// A '*' slot always writes '*'; a '0' slot writes the next value
// character. Separators are written only while there are still value
// characters left to consume. Stops when value characters run out.
func applyPattern(value, pattern string) string {
	var b strings.Builder
	i := 0
	for _, slot := range pattern {
		if slot == '0' || slot == '*' {
			if i >= len(value) {
				break
			}
			if slot == '*' {
				b.WriteByte('*')
			} else {
				b.WriteByte(value[i])
			}
			i++
			continue
		}
		if i < len(value) {
			b.WriteRune(slot)
		}
	}
	return b.String()
}
