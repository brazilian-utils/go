package licenseplate

import (
	"math/rand"
	"regexp"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

const (
	plateSize = 7

	oldFormat      = "LLLNNNN"
	mercosulFormat = "LLLNLNN"
)

var (
	// maskedRegex accepts separators only between the third character and the
	// last four.
	maskedRegex   = regexp.MustCompile(`^[A-Za-z]{3}` + helpers.Separators + `[0-9A-Za-z]{4}$`)
	oldRegex      = regexp.MustCompile(`^[A-Z]{3}[0-9]{4}$`)
	mercosulRegex = regexp.MustCompile(`^[A-Z]{3}[0-9][A-Z][0-9]{2}$`)

	headRegex         = regexp.MustCompile(`^[A-Z]{1,3}$`)
	oldTailRegex      = regexp.MustCompile(`^[0-9]{1,4}$`)
	mercosulTailRegex = regexp.MustCompile(`^[0-9][A-Z][0-9]{0,2}$`)
)

// IsValidOptions controls IsValid.
type IsValidOptions struct {
	// Format restricts the check to one format: "LLLNNNN" (old) or "LLLNLNN"
	// (Mercosul). Omitted or unknown, both are accepted.
	Format string
}

// IsValid checks if a Brazilian license plate is valid: the old format
// (ABC1234) or the Mercosul format (ABC1D23), in any case. Whitespace around
// the plate is ignored and separators (whitespace, '.', '-' and '/') are
// accepted only between the third character and the last four.
func IsValid(plate string, opts ...IsValidOptions) bool {
	format := GetFormat(plate)
	if len(opts) > 0 && (opts[0].Format == oldFormat || opts[0].Format == mercosulFormat) {
		return format == opts[0].Format
	}
	return format != ""
}

// GetFormat returns the format of a license plate:
// "LLLNNNN" for old format, "LLLNLNN" for Mercosul, or empty string if invalid.
func GetFormat(plate string) string {
	if !maskedRegex.MatchString(helpers.TrimSpace(plate)) {
		return ""
	}
	parsed := Parse(plate)
	switch {
	case oldRegex.MatchString(parsed):
		return oldFormat
	case mercosulRegex.MatchString(parsed):
		return mercosulFormat
	}
	return ""
}

// Format formats a license plate in upper case. Old format gets a dash:
// "ABC-1234". Mercosul has no separator: "ABC1E34". A partial plate is
// formatted as far as it goes ("abc1" gives "ABC-1") and characters other than
// letters and digits are dropped. Returns empty string if the value cannot
// start a valid plate.
func Format(plate string) string {
	parsed := Parse(plate)
	head, tail := parsed, ""
	if len(parsed) > 3 {
		head, tail = parsed[:3], parsed[3:]
	}
	switch {
	case !headRegex.MatchString(head):
		return ""
	case tail == "", mercosulTailRegex.MatchString(tail):
		return parsed
	case oldTailRegex.MatchString(tail):
		return head + "-" + tail
	}
	return ""
}

// ConvertToMercosul converts an old format plate (LLLNNNN) to Mercosul (LLLNLNN).
// The 5th character (second digit) is converted to a letter (0→A, 1→B, ..., 9→J).
// Accepts the plate as IsValid does. Returns empty string if the input is not a
// valid old format plate.
func ConvertToMercosul(plate string) string {
	if GetFormat(plate) != oldFormat {
		return ""
	}
	parsed := Parse(plate)
	return parsed[:4] + string('A'+parsed[4]-'0') + parsed[5:]
}

// RemoveSymbols removes the formatting symbol ('-'), keeping everything
// else (including whitespace) unchanged.
func RemoveSymbols(value string) string {
	return strings.ReplaceAll(value, "-", "")
}

// Parse keeps only the ASCII letters and digits of a license plate,
// upper-cased and capped to 7 characters.
func Parse(value string) string {
	parsed := helpers.OnlyAlphanumeric(value)
	if len(parsed) > plateSize {
		parsed = parsed[:plateSize]
	}
	return parsed
}

// Generate generates a random license plate in the given format.
// format must be "LLLNLNN" (Mercosul, the default) or "LLLNNNN" (old
// format); any other value falls back to the default. The fifth character of
// a Mercosul plate is drawn from K to Z: A to J are only given to converted old
// format plates (Resolução CONTRAN nº 969/2022, Anexo II).
func Generate(format ...string) string {
	f := mercosulFormat
	if len(format) > 0 && format[0] == oldFormat {
		f = oldFormat
	}

	const letters = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	plate := make([]byte, plateSize)
	for i := range plate {
		switch {
		case f[i] == 'N':
			plate[i] = byte('0' + rand.Intn(10))
		case i == 4:
			plate[i] = letters[10+rand.Intn(len(letters)-10)]
		default:
			plate[i] = letters[rand.Intn(len(letters))]
		}
	}
	return string(plate)
}
