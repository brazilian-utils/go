// Package isbn formats, parses, validates and reads an ISBN-13
// (International Standard Book Number).
package isbn

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

//go:generate go run ../internal/generate/isbn

//go:embed data.json
var rawData []byte

const (
	isbnSize   = 13
	prefixSize = 3
	// rangeSize is the number of digits the ranges are written with.
	rangeSize = 7
)

// rule is the length of an element for the values up to Max, from where
// the previous rule ended.
type rule struct {
	Max    int `json:"max"`
	Length int `json:"length"`
}

type group struct {
	Agency string `json:"agency"`
	Rules  []rule `json:"rules"`
}

// sourceFile is the RangeMessage of the International ISBN Agency.
type sourceFile struct {
	// Prefixes has the lengths of the registration group of each GS1
	// prefix.
	Prefixes map[string][]rule `json:"prefixes"`
	// Data has the agency and the lengths of the registrant of each
	// "prefix-group".
	Data map[string]group `json:"data"`
}

var ranges sourceFile

func init() {
	if err := json.Unmarshal(rawData, &ranges); err != nil {
		panic("isbn: failed to parse embedded data.json: " + err.Error())
	}
}

var isbnRegex = regexp.MustCompile(`^9` + helpers.Separators + `7` + helpers.Separators + `[89](?:` + helpers.Separators + `\d){10}$`)

// IsValid validates an ISBN-13: prefix 978 or 979 and the modulus 10 check
// digit, with or without separators. An ISBN-10 and an ISMN (979-0) are
// invalid.
func IsValid(value string) bool {
	trimmed := helpers.TrimSpace(value)
	if !isbnRegex.MatchString(trimmed) {
		return false
	}
	digits := helpers.OnlyNumbers(trimmed)
	if strings.HasPrefix(digits, "9790") {
		return false
	}
	last := isbnSize - 1
	return helpers.GS1CheckDigit(digits[:last]) == int(digits[last]-'0')
}

// Info is the parsed ISBN-13.
type Info struct {
	// ISBN is the number with digits only.
	ISBN              string `json:"isbn"`
	Prefix            string `json:"prefix"`
	RegistrationGroup string `json:"registrationGroup"`
	Registrant        string `json:"registrant"`
	Publication       string `json:"publication"`
	CheckDigit        int    `json:"checkDigit"`
	// Agency is the name of the registration group, as the International
	// ISBN Agency writes it.
	Agency string `json:"agency"`
	// IsBrazilian reports whether the group is a Brazilian one (978-65 or
	// 978-85).
	IsBrazilian bool `json:"isBrazilian"`
}

// elementSize returns the length of the element digits start with; 0 when
// its range is not assigned.
func elementSize(rules []rule, digits string) int {
	padded := (digits + strings.Repeat("0", rangeSize))[:rangeSize]
	value, _ := strconv.Atoi(padded)
	for _, r := range rules {
		if value <= r.Max {
			return r.Length
		}
	}
	return 0
}

// GetInfo splits an ISBN-13 into its elements, by the ranges of the
// International ISBN Agency; returns nil when the value is not a valid
// ISBN-13 or is in a range not assigned yet.
func GetInfo(value string) *Info {
	if !IsValid(value) {
		return nil
	}
	isbn := Parse(value)
	prefix := isbn[:prefixSize]
	body := isbn[prefixSize : isbnSize-1]

	groupSize := elementSize(ranges.Prefixes[prefix], body)
	registrationGroup, rest := body[:groupSize], body[groupSize:]
	g, ok := ranges.Data[prefix+"-"+registrationGroup]
	if !ok {
		return nil
	}
	registrantSize := elementSize(g.Rules, rest)
	if registrantSize == 0 {
		return nil
	}

	return &Info{
		ISBN:              isbn,
		Prefix:            prefix,
		RegistrationGroup: registrationGroup,
		Registrant:        rest[:registrantSize],
		Publication:       rest[registrantSize:],
		CheckDigit:        int(isbn[isbnSize-1] - '0'),
		Agency:            g.Agency,
		IsBrazilian:       g.Agency == "Brazil",
	}
}

// Format formats an ISBN-13 with hyphens between its elements, e.g.
// "978-85-333-0227-3". Unlike the other formatters, it needs a complete
// and valid number, because the position of the hyphens depends on it:
// returns an empty string whenever GetInfo would return nil.
func Format(value string) string {
	info := GetInfo(value)
	if info == nil {
		return ""
	}
	return strings.Join([]string{
		info.Prefix,
		info.RegistrationGroup,
		info.Registrant,
		info.Publication,
		strconv.Itoa(info.CheckDigit),
	}, "-")
}

// Parse removes ISBN formatting and keeps only digits, capped to 13
// digits.
func Parse(value string) string {
	return helpers.ParseDigits(value, isbnSize)
}
