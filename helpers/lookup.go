package helpers

import (
	"reflect"
	"strconv"
	"strings"
	"unicode"
)

// MaxSafeInteger is JavaScript's Number.MAX_SAFE_INTEGER, the largest
// number the shared contract reads as a code.
const MaxSafeInteger = 1<<53 - 1

// Whitespace has the regular expression ranges of the characters JavaScript
// reads as whitespace, for use inside a class.
const Whitespace = `\s\v\p{Z}\x{FEFF}`

// Separators is the regular expression class of the usual mask
// separators (Whitespace, '.', '-' and '/'), any number of them.
const Separators = `[` + Whitespace + `.\-/]*`

// TrimSpace removes the Whitespace around a value. Unlike strings.TrimSpace,
// it removes U+FEFF (byte order mark) and keeps U+0085, as JavaScript does.
func TrimSpace(value string) string {
	return strings.TrimFunc(value, func(r rune) bool {
		return r >= '\t' && r <= '\r' || r == '\uFEFF' || unicode.Is(unicode.Z, r)
	})
}

// LookupString returns the text of a code given as a string or as a
// non-negative integer of any integer type, up to MaxSafeInteger. The
// second result is false for anything else.
func LookupString(value interface{}) (string, bool) {
	if s, ok := value.(string); ok {
		return s, true
	}
	v := reflect.ValueOf(value)
	switch {
	case !v.IsValid():
		return "", false
	case v.CanInt():
		if n := v.Int(); n >= 0 && n <= MaxSafeInteger {
			return strconv.FormatInt(n, 10), true
		}
	case v.CanUint():
		if n := v.Uint(); n <= MaxSafeInteger {
			return strconv.FormatUint(n, 10), true
		}
	}
	return "", false
}

// PadLookupCode returns the text of a code (see LookupString) without
// surrounding whitespace, left-padded with zeros to size when it is
// written with digits only.
func PadLookupCode(value interface{}, size int) (string, bool) {
	raw, ok := LookupString(value)
	if !ok {
		return "", false
	}
	code := TrimSpace(raw)
	if IsDigits(code) {
		code = PadLeft(code, size)
	}
	return code, true
}

// ParseDigits keeps only the digits of a code (see LookupString), capped
// to size.
func ParseDigits(value interface{}, size int) string {
	raw, ok := LookupString(value)
	if !ok {
		return ""
	}
	digits := OnlyNumbers(raw)
	if len(digits) > size {
		digits = digits[:size]
	}
	return digits
}

// IsDigits verifies if a string is not empty and has only the digits 0-9.
func IsDigits(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return value != ""
}

// PadLeft left-pads a string with zeros up to size.
func PadLeft(value string, size int) string {
	if len(value) >= size {
		return value
	}
	return strings.Repeat("0", size-len(value)) + value
}

// OnlyAlphanumeric keeps only the ASCII letters and digits of a string,
// upper-cased.
func OnlyAlphanumeric(value string) string {
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= '0' && r <= '9', r >= 'A' && r <= 'Z':
			b.WriteRune(r)
		case r >= 'a' && r <= 'z':
			b.WriteRune(r - 'a' + 'A')
		}
	}
	return b.String()
}

// Mask writes value over pattern, where each '0' is a slot and anything
// else a separator, as far as the value goes. Extra characters are
// ignored. With pad, a value that is not empty is first left-padded with
// zeros to the number of slots.
func Mask(value, pattern string, pad bool) string {
	if value == "" {
		return ""
	}
	if pad {
		value = PadLeft(value, strings.Count(pattern, "0"))
	}
	var b strings.Builder
	i := 0
	for _, slot := range pattern {
		if i >= len(value) {
			break
		}
		if slot == '0' {
			b.WriteByte(value[i])
			i++
		} else {
			b.WriteRune(slot)
		}
	}
	return b.String()
}

// MaskDigits applies Mask to the digits of a code (see LookupString).
func MaskDigits(value interface{}, pattern string, pad bool) string {
	raw, ok := LookupString(value)
	if !ok {
		return ""
	}
	return Mask(OnlyNumbers(raw), pattern, pad)
}
