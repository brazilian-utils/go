// Package gtin validates and reads a GTIN (Global Trade Item Number, the
// former EAN), the number of a product bar code.
package gtin

import (
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

const (
	// gtin14Size is the length every GTIN is normalized to, with zeros on
	// the left.
	gtin14Size = 14
	prefixSize = 3
)

var types = map[int]string{8: "GTIN-8", 12: "GTIN-12", 13: "GTIN-13", 14: "GTIN-14"}

// IsValidOptions controls IsValid.
type IsValidOptions struct {
	// Lengths restricts the accepted lengths (8, 12, 13 and 14). An empty
	// (non-nil) slice rejects everything. Default: every length.
	Lengths []int
}

// IsValid validates a GTIN-8, GTIN-12, GTIN-13 or GTIN-14: digits only,
// not all zeros, with the GS1 modulus 10 check digit.
func IsValid(value string, opts ...IsValidOptions) bool {
	digits := strings.TrimSpace(value)
	if !helpers.IsDigits(digits) || strings.Trim(digits, "0") == "" {
		return false
	}
	if _, ok := types[len(digits)]; !ok {
		return false
	}
	if len(opts) > 0 && opts[0].Lengths != nil && !helpers.ContainsInt(opts[0].Lengths, len(digits)) {
		return false
	}
	last := len(digits) - 1
	return helpers.GS1CheckDigit(digits[:last]) == int(digits[last]-'0')
}

// Info is the parsed GTIN.
type Info struct {
	// Type is "GTIN-8", "GTIN-12", "GTIN-13" or "GTIN-14".
	Type   string `json:"type"`
	Length int    `json:"length"`
	// Prefix is the 3-digit GS1 prefix (the GS1-8 prefix of a GTIN-8).
	Prefix string `json:"prefix"`
	// IsBrazilian reports whether the prefix was assigned by GS1 Brasil
	// (789 or 790). It is not the origin of the product.
	IsBrazilian bool `json:"isBrazilian"`
	// IsRestrictedCirculation reports whether the number is for internal
	// use (in a store or a region), not unique worldwide.
	IsRestrictedCirculation bool `json:"isRestrictedCirculation"`
	CheckDigit              int  `json:"checkDigit"`
}

// GetInfo parses a GTIN into its fields; returns nil whenever IsValid
// would return false.
func GetInfo(value string) *Info {
	if !IsValid(value) {
		return nil
	}
	digits := strings.TrimSpace(value)
	normalized := helpers.PadLeft(digits, gtin14Size)

	// The indicator digit of a GTIN-14 comes before the prefix; 5 more
	// zeros after it mean a GTIN-8 inside.
	start := 1
	isGS18 := normalized[1:6] == "00000"
	if isGS18 {
		start = 6
	}
	prefix := normalized[start : start+prefixSize]

	restricted := strings.HasPrefix(prefix, "02") || strings.HasPrefix(prefix, "04") || prefix[0] == '2'
	if isGS18 {
		restricted = prefix[0] == '0' || prefix[0] == '2'
	}

	return &Info{
		Type:                    types[len(digits)],
		Length:                  len(digits),
		Prefix:                  prefix,
		IsBrazilian:             prefix == "789" || prefix == "790",
		IsRestrictedCirculation: restricted,
		CheckDigit:              int(digits[len(digits)-1] - '0'),
	}
}
