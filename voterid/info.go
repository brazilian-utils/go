package voterid

import (
	"regexp"

	"github.com/brazilian-utils/go/helpers"
)

const voterIDSize = 12

// voterIDRegex accepts the sequential number (up to 8 digits, its leading
// zeros may be left out), the federative union and the check digits, with
// any of the usual separators between the groups of the mask.
var voterIDRegex = regexp.MustCompile(`^` + helpers.Separators + `(?:(?:\d{1,4}` + helpers.Separators + `)?\d{4}|\d{1,3})` +
	helpers.Separators + `\d{2}` + helpers.Separators + `\d{2}` + helpers.Separators + `$`)

// Info is the parsed voter ID.
type Info struct {
	SequentialNumber string `json:"sequentialNumber"`
	// FederativeUnion is the 2-digit code the TSE gives the state.
	FederativeUnion string `json:"federativeUnion"`
	// StateCode is the 2-letter code of the state; nil for a voter ID
	// issued abroad (federative union "28").
	StateCode   *string `json:"stateCode"`
	CheckDigits string  `json:"checkDigits"`
}

// GetInfo parses a voter ID into its fields; returns nil when it is not
// valid. It differs from IsValid about the format: only whitespace, '.',
// '-' and '/' between the groups are accepted, not any character anywhere,
// the leading zeros of the sequential number may be left out, and the
// 13-digit numbers of SP and MG are not accepted.
func GetInfo(value string) *Info {
	if !voterIDRegex.MatchString(value) {
		return nil
	}
	digits := helpers.PadLeft(helpers.OnlyNumbers(value), voterIDSize)
	if !IsValid(digits) {
		return nil
	}

	info := &Info{
		SequentialNumber: getSequentialNumber(digits),
		FederativeUnion:  getFederativeUnion(digits),
		CheckDigits:      getVerifyingDigits(digits),
	}
	for state, code := range stateToFUCode {
		if code == info.FederativeUnion && state != "ZZ" {
			info.StateCode = &state
		}
	}
	return info
}
