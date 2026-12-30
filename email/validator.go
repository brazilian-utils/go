package email

import (
	"regexp"
	"strings"
)

// maxLength and maxLocalLength bound the address and its part before the "@"
// (RFC 5321).
const (
	maxLength      = 254
	maxLocalLength = 64
)

// emailRegex has the characters of the local part, which may not end in a
// dot or an apostrophe, labels of up to 63 characters that neither start nor
// end with a hyphen, and a top-level domain of letters or in Punycode.
var emailRegex = regexp.MustCompile(
	`^[a-zA-Z0-9_'+\-.]*[a-zA-Z0-9_+\-]@` +
		`(?:[a-zA-Z0-9](?:[a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.)+` +
		`(?:[a-zA-Z]{2,63}|[xX][nN]--[a-zA-Z0-9\-]{0,58}[a-zA-Z0-9])$`,
)

// IsValid checks if a string corresponds to a valid email address.
func IsValid(email string) bool {
	return len(email) <= maxLength &&
		strings.Index(email, "@") <= maxLocalLength &&
		!strings.HasPrefix(email, ".") &&
		!strings.Contains(email, "..") &&
		emailRegex.MatchString(email)
}
