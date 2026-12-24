package cep

import (
	"fmt"
	"math/rand"
	"regexp"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

// Every CEP has exactly 8 digits
const cepSize = 8

const pattern = "00000-000"

var separatorsRegex = regexp.MustCompile(`[` + helpers.Whitespace + `.\-/]`)

// IsValid checks if a given CEP (Postal Code) is valid. value may be a
// string with 8 digits, ignoring whitespace, '.', '-' and '/' anywhere in it,
// or a non-negative integer of 8 digits. It does not check whether the CEP
// is in use.
func IsValid(value interface{}) bool {
	raw, ok := helpers.LookupString(value)
	if !ok {
		return false
	}
	digits := separatorsRegex.ReplaceAllString(raw, "")
	return len(digits) == cepSize && helpers.IsDigits(digits)
}

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to 8 digits first.
	Pad bool
}

// Format formats a CEP, a string or a non-negative integer, with the mask
// "00000-000", as far as its digits go. Extra digits are ignored.
func Format(value interface{}, opts ...FormatOptions) string {
	return helpers.MaskDigits(value, pattern, len(opts) > 0 && opts[0].Pad)
}

// Generate generates a random 8-digit CEP string inside the ranges the
// Correios assign to the states.
func Generate() string {
	total := 0
	for _, r := range ranges {
		total += r.end - r.start + 1
	}
	offset := rand.Intn(total)
	for _, r := range ranges {
		size := r.end - r.start + 1
		if offset < size {
			return fmt.Sprintf("%08d", r.start+offset)
		}
		offset -= size
	}
	return ""
}

// RemoveSymbols removes the CEP formatting symbol ('-'), keeping
// everything else unchanged.
func RemoveSymbols(value string) string {
	return strings.ReplaceAll(value, "-", "")
}

// Parse removes CEP formatting from a string or a non-negative integer and
// keeps only digits, capped to 8 digits.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, cepSize)
}
