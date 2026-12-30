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
	tribunals []int
}

// codes lists every code from first to last, followed by others.
func codes(first, last int, others ...int) []int {
	var list []int
	for tr := first; tr <= last; tr++ {
		list = append(list, tr)
	}
	return append(list, others...)
}

var segments = map[string]segment{
	"1": {"supreme-federal-court", codes(0, 0)},
	"2": {"national-council-of-justice", codes(0, 0)},
	"3": {"superior-court-of-justice", codes(0, 0)},
	"4": {"federal", codes(1, 6, 90)},
	"5": {"labor", codes(0, 24, 90)},
	"6": {"electoral", codes(0, 27)},
	"7": {"military", codes(0, 12)},
	"8": {"state", codes(1, 27)},
	"9": {"state-military", codes(13, 13, 21, 26)},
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

// GetInfo parses a legal process ID into its fields; returns nil when it is not
// valid (see IsValid).
func GetInfo(value string) *Info {
	trimmed := helpers.TrimSpace(value)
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
	if tr, _ := strconv.Atoi(tribunalCode); !helpers.ContainsInt(seg.tribunals, tr) {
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
