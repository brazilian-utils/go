package legalprocess

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

// processRegex accepts the digits with any of the usual separators between
// the groups of the mask.
var processRegex = regexp.MustCompile(`^` + strings.Join([]string{
	`\d{7}`, `\d{2}`, `\d{4}`, `\d`, `\d{2}`, `\d{4}`,
}, helpers.Separators) + `$`)

// segment is a segment of the Judiciary (field J) and the tribunals (field
// TR) Resolução CNJ nº 65/2008 gives it: 00 is the superior court and 90
// the council of the segment.
type segment struct {
	name      string
	tribunals func(tr int) bool
}

func between(first, last int, others ...int) func(int) bool {
	return func(tr int) bool {
		return tr >= first && tr <= last || helpers.ContainsInt(others, tr)
	}
}

var segments = map[string]segment{
	"1": {"supreme-federal-court", between(0, 0)},
	"2": {"national-council-of-justice", between(0, 0)},
	"3": {"superior-court-of-justice", between(0, 0)},
	"4": {"federal", between(1, 6, 90)},
	"5": {"labor", between(0, 24, 90)},
	"6": {"electoral", between(0, 27)},
	"7": {"military", between(0, 12)},
	"8": {"state", between(1, 27)},
	"9": {"state-military", between(13, 13, 21, 26)},
}

// Info is the parsed legal process ID.
type Info struct {
	SequentialNumber string `json:"sequentialNumber"`
	CheckDigits      string `json:"checkDigits"`
	Year             int    `json:"year"`
	// Segment is the name of the segment of the Judiciary: one of
	// "supreme-federal-court", "national-council-of-justice",
	// "superior-court-of-justice", "federal", "labor", "electoral",
	// "military", "state" or "state-military".
	Segment string `json:"segment"`
	// SegmentCode is the digit (J) of the segment.
	SegmentCode string `json:"segmentCode"`
	// TribunalCode is the 2-digit code (TR) of the tribunal.
	TribunalCode string `json:"tribunalCode"`
	// OriginUnit is the 4-digit code (OOOO) of the unit of origin. It is
	// not checked against any table.
	OriginUnit string `json:"originUnit"`
}

// GetInfo parses a legal process ID into its fields; returns nil when the
// format, the checksum or the tribunal is not valid. It differs from
// IsValid: the tribunals are the ones of Resolução CNJ nº 65/2008 (IsValid
// has the Supreme Federal Court under 01, for instance, and not under 00),
// the unit of origin is not checked, and whitespace and '/' are accepted
// between the groups too.
func GetInfo(value string) *Info {
	trimmed := strings.TrimSpace(value)
	if !processRegex.MatchString(trimmed) {
		return nil
	}
	digits := helpers.OnlyNumbers(trimmed)
	if checksum(digits[:7]+digits[9:]) != digits[7:9] {
		return nil
	}

	segmentCode, tribunalCode := digits[13:14], digits[14:16]
	seg, ok := segments[segmentCode]
	if !ok {
		return nil
	}
	if tr, _ := strconv.Atoi(tribunalCode); !seg.tribunals(tr) {
		return nil
	}

	year, _ := strconv.Atoi(digits[9:13])
	return &Info{
		SequentialNumber: digits[:7],
		CheckDigits:      digits[7:9],
		Year:             year,
		Segment:          seg.name,
		SegmentCode:      segmentCode,
		TribunalCode:     tribunalCode,
		OriginUnit:       digits[16:],
	}
}
