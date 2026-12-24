// Package iban formats, parses and validates a Brazilian IBAN
// (International Bank Account Number).
package iban

import (
	"regexp"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

const ibanSize = 29

// bareRegex matches the compact 29-character Brazilian IBAN. The owner is never
// "0", and the bank ISPB may have letters.
var bareRegex = regexp.MustCompile(`^BR\d{2}[0-9A-Z]{8}\d{5}\d{10}[A-Z][1-9A-Z]$`)

// groupedRegex matches groups of 4 characters, where only the last one may be
// shorter, with any run of separators between them.
var groupedRegex = regexp.MustCompile(`^[A-Za-z0-9]{4}(?:` + helpers.Separators + `[A-Za-z0-9]{4})*(?:` + helpers.Separators + `[A-Za-z0-9]{1,3})?$`)

// Parse removes IBAN formatting, keeps letters and digits upper-cased,
// capped to 29 characters. value may be a string or a non-negative integer.
func Parse(value interface{}) string {
	raw, ok := helpers.LookupString(value)
	if !ok {
		return ""
	}
	cleaned := helpers.OnlyAlphanumeric(raw)
	if len(cleaned) > ibanSize {
		cleaned = cleaned[:ibanSize]
	}
	return cleaned
}

// FormatOptions is reserved for future options (none defined yet).
type FormatOptions struct{}

// Format formats an IBAN in the ISO 13616 print grouping: blocks of 4
// characters separated by spaces, upper-cased. Does not validate. The
// result is capped at the 29 characters of a Brazilian IBAN.
func Format(value string) string {
	cleaned := Parse(value)
	if cleaned == "" {
		return ""
	}

	var b strings.Builder
	for i := 0; i < len(cleaned); i += 4 {
		if i > 0 {
			b.WriteString(" ")
		}
		end := i + 4
		if end > len(cleaned) {
			end = len(cleaned)
		}
		b.WriteString(cleaned[i:end])
	}
	return b.String()
}

// IsValid validates a Brazilian IBAN; any other country is invalid.
// Accepts the compact form or groups of 4 split by whitespace, '.', '-' or
// '/', in any case; a separator inside a group makes it invalid.
func IsValid(value string) bool {
	if !groupedRegex.MatchString(strings.TrimSpace(value)) {
		return false
	}
	cleaned := helpers.OnlyAlphanumeric(value)
	return bareRegex.MatchString(cleaned) && mod97(cleaned) == 1
}

// mod97 computes the ISO 7064 MOD 97-10 remainder over the IBAN: the
// first 4 characters move to the end, then each letter is replaced with
// its numeric value (A=10, ..., Z=35), and the resulting decimal string
// is reduced mod 97 digit by digit.
func mod97(iban string) int {
	rearranged := iban[4:] + iban[:4]
	var numeric strings.Builder
	for _, r := range rearranged {
		if r >= '0' && r <= '9' {
			numeric.WriteRune(r)
		} else {
			numeric.WriteString(itoa(int(r) - 'A' + 10))
		}
	}

	remainder := 0
	for _, r := range numeric.String() {
		remainder = (remainder*10 + int(r-'0')) % 97
	}
	return remainder
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}

// Info is the parsed Brazilian IBAN.
type Info struct {
	CountryCode string
	CheckDigits string
	BankISPB    string
	Branch      string
	Account     string
	AccountType string
	Owner       string
}

// GetInfo parses a Brazilian IBAN into its fields; returns nil whenever
// IsValid would return false.
func GetInfo(value string) *Info {
	if !IsValid(value) {
		return nil
	}
	cleaned := helpers.OnlyAlphanumeric(value)

	return &Info{
		CountryCode: cleaned[0:2],
		CheckDigits: cleaned[2:4],
		BankISPB:    cleaned[4:12],
		Branch:      cleaned[12:17],
		Account:     cleaned[17:27],
		AccountType: cleaned[27:28],
		Owner:       cleaned[28:29],
	}
}
