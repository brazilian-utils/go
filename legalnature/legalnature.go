package legalnature

import (
	"math/rand"
	"regexp"
	"strconv"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

const codeSize = 4

var codeRegex = regexp.MustCompile(`^\d{3}` + helpers.Separators + `\d$`)

// normalize accepts the 4 digits, the "NNN-N" mask (any separators between the
// groups) or a non-negative integer.
func normalize(value interface{}) string {
	raw, ok := helpers.LookupString(value)
	if !ok || !codeRegex.MatchString(strings.TrimSpace(raw)) {
		return ""
	}
	return helpers.OnlyNumbers(raw)
}

// IsValid checks if a value corresponds to a valid Natureza Jurídica code.
// Accepts the 4 digits, the "NNN-N" mask, with any separators (whitespace, '.',
// '-' and '/') after the third digit only, or a non-negative integer. The 92
// codes in force are accepted, plus the retired codes this dataset knows about.
func IsValid(code interface{}) bool {
	_, ok := byCode[normalize(code)]
	return ok
}

// GetDescription retrieves the description of a Natureza Jurídica code.
// Returns empty string if the code is not found.
func GetDescription(code string) string {
	return byCode[normalize(code)].Description
}

// ListAll returns a copy of the in-force Natureza Jurídica table
// (code -> description).
//
// Deprecated: kept for backward compatibility; prefer List.
func ListAll() map[string]string {
	return List()
}

// ListOptions controls List.
type ListOptions struct {
	// IncludeRetired also includes the retired codes this dataset knows
	// about.
	IncludeRetired bool
}

// List returns the legal nature table as a map from code to description.
// Only the 92 codes in force by default; opts[0].IncludeRetired also
// includes the retired ones.
func List(opts ...ListOptions) map[string]string {
	list := inForce
	if len(opts) > 0 && opts[0].IncludeRetired {
		list = all
	}

	result := make(map[string]string, len(list))
	for _, ln := range list {
		result[ln.Code] = ln.Description
	}
	return result
}

// Get looks a legal nature code up, in the forms IsValid accepts; returns nil
// for an unknown code.
func Get(value interface{}) *LegalNature {
	ln, ok := byCode[normalize(value)]
	if !ok {
		return nil
	}
	ln = ln.clone()
	return &ln
}

// ListByCategoryOptions controls ListByCategory.
type ListByCategoryOptions struct {
	// IncludeRetired also includes the retired codes of the category.
	IncludeRetired bool
}

// ListByCategory returns every legal nature of a CONCLA category (the
// first digit of the code), sorted by code. category is the digit, as a string
// or as an integer; anything else, such as a full code ("2062") or a padded
// value (" 2"), is not a category and returns an empty list.
func ListByCategory(category interface{}, opts ...ListByCategoryOptions) []LegalNature {
	result := make([]LegalNature, 0)
	digit, ok := helpers.LookupString(category)
	if !ok || len(digit) != 1 {
		return result
	}

	list := inForce
	if len(opts) > 0 && opts[0].IncludeRetired {
		list = all
	}
	for _, ln := range list {
		if strings.HasPrefix(ln.Code, digit) {
			result = append(result, ln.clone())
		}
	}
	return result
}

// ListByCategoryNumber is a convenience overload of ListByCategory for a
// numeric category; ListByCategory accepts it too.
func ListByCategoryNumber(category int, opts ...ListByCategoryOptions) []LegalNature {
	return ListByCategory(strconv.Itoa(category), opts...)
}

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to 4 digits first.
	Pad bool
}

// Format formats a legal nature code as "NNN-N", masking as far as the
// digits go.
func Format(value interface{}, opts ...FormatOptions) string {
	return helpers.MaskDigits(value, "000-0", len(opts) > 0 && opts[0].Pad)
}

// Parse removes legal nature formatting and keeps only digits, capped to
// 4 digits.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, codeSize)
}

// Generate generates a random valid legal nature code, drawn only among
// the codes in force.
func Generate() string {
	return inForce[rand.Intn(len(inForce))].Code
}
