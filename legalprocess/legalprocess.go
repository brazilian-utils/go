package legalprocess

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/brazilian-utils/go/helpers"
)

const processSize = 20

// IsValid checks if a legal process ID is valid: the 20 digits, with any of the
// separators (whitespace, '.', '-' and '/') between the groups of the mask, the
// check digits and a tribunal that exists in its segment of the Judiciary
// (Resolução CNJ nº 65/2008). The unit of origin is not checked: each tribunal
// sets its own codes.
func IsValid(legalProcessID string) bool {
	return GetInfo(legalProcessID) != nil
}

// FormatOptions controls Format.
type FormatOptions struct {
	// Pad left-pads the value with zeros to 20 digits first.
	Pad bool
}

// Format formats a legal process ID with the mask "NNNNNNN-DD.YYYY.J.TT.OOOO";
// only the structure changes (use IsValid to check the ID). Masks as far as the
// digits go.
func Format(value interface{}, opts ...FormatOptions) string {
	return helpers.MaskDigits(value, "0000000-00.0000.0.00.0000", len(opts) > 0 && opts[0].Pad)
}

// GenerateOptions controls Generate.
type GenerateOptions struct {
	// Year sets the AAAA field, from the current year to 9999 (default: the
	// current year).
	Year int
	// HasYear reports whether Year was explicitly set, so that 0 is out of
	// range instead of the default.
	HasYear bool
	// Court sets the segment J, 1 to 9 (default: random).
	Court int
	// HasCourt reports whether Court was explicitly set, so that 0 is out of
	// range instead of the default.
	HasCourt bool
}

// Generate generates a random valid legal process ID (20 digits,
// unformatted), of a tribunal of the segment. Returns "" when the year or the
// segment is out of range.
func Generate(opts ...GenerateOptions) string {
	var o GenerateOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	currentYear := time.Now().Year()
	year := o.Year
	if year == 0 && !o.HasYear {
		year = currentYear
	}
	court := o.Court
	if court == 0 && !o.HasCourt {
		court = rand.Intn(len(segments)) + 1
	}
	seg, ok := segments[strconv.Itoa(court)]
	if !ok || year < currentYear || year > 9999 {
		return ""
	}

	sequential := fmt.Sprintf("%07d", rand.Intn(10000000))
	tribunal := seg.tribunals[rand.Intn(len(seg.tribunals))]
	rest := fmt.Sprintf("%04d%d%02d%04d", year, court, tribunal, rand.Intn(10000))
	return sequential + checksum(sequential+rest) + rest
}

// RemoveSymbols removes the legal process formatting symbols ('.', '-'),
// keeping everything else unchanged.
func RemoveSymbols(value string) string {
	return strings.NewReplacer(".", "", "-", "").Replace(value)
}

// Parse removes legal process formatting and keeps only digits, capped to
// 20 digits.
func Parse(value interface{}) string {
	return helpers.ParseDigits(value, processSize)
}

// checksum computes the 2-digit verification code.
// ISO 7064 MOD 97-10, per CNJ Resolução 65/2008 art. 1º §2º:
// DD = 98 - ((N * 100) % 97), zero-padded.
func checksum(basenum string) string {
	// Compute basenum % 97 digit by digit to avoid overflow
	remainder := 0
	for _, ch := range basenum {
		remainder = (remainder*10 + int(ch-'0')) % 97
	}
	// (basenum * 100) % 97 = (remainder * 100) % 97
	result := 98 - (remainder*100)%97
	return fmt.Sprintf("%02d", result)
}
