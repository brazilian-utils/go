package date

import (
	"regexp"
	"strconv"
	"time"

	"github.com/brazilian-utils/go/helpers"
)

var dateRegex = regexp.MustCompile(`^\d{2}/\d{2}/\d{4}$`)
var isoDateRegex = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// Month names in lowercase, per Brazilian orthographic norm (months are
// common nouns, not proper nouns) and the LOA extenso convention (Lei
// 14.822/2024).
var monthNames = []string{
	"",
	"janeiro", "fevereiro", "março", "abril",
	"maio", "junho", "julho", "agosto",
	"setembro", "outubro", "novembro", "dezembro",
}

var weekdayNames = []string{
	"domingo", "segunda-feira", "terça-feira", "quarta-feira",
	"quinta-feira", "sexta-feira", "sábado",
}

// ConvertDateToTextOptions controls ConvertDateToText.
type ConvertDateToTextOptions struct {
	// Style is "full" (default), with the day and the year in words, or
	// "month", with only the month in words ("1º de janeiro de 2024").
	Style string
	// Weekday writes the day of the week first ("segunda-feira, ...").
	Weekday bool
}

// ConvertDateToText converts a date to its Portuguese text representation.
// The value is a time.Time or a string in the Brazilian (dd/mm/yyyy) or ISO
// (yyyy-mm-dd) format. Returns an empty string for anything else, a date
// that does not exist, a year before 1 or the zero time.Time.
func ConvertDateToText(value interface{}, opts ...ConvertDateToTextOptions) string {
	t, ok := readDate(value)
	if !ok || t.Year() < 1 {
		return ""
	}
	var o ConvertDateToTextOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	day := helpers.NumberToPortuguese(int64(t.Day()))
	year := helpers.NumberToPortuguese(int64(t.Year()))
	if o.Style == "month" {
		day = strconv.Itoa(t.Day())
		year = strconv.Itoa(t.Year())
	}
	if t.Day() == 1 {
		day = "primeiro"
		if o.Style == "month" {
			day = "1º"
		}
	}

	words := day + " de " + monthNames[t.Month()] + " de " + year
	if o.Weekday {
		return weekdayNames[t.Weekday()] + ", " + words
	}
	return words
}

func readDate(value interface{}) (time.Time, bool) {
	switch v := value.(type) {
	case time.Time:
		return v, !v.IsZero()
	case string:
		layout := ""
		switch {
		case dateRegex.MatchString(v):
			layout = "02/01/2006"
		case isoDateRegex.MatchString(v):
			layout = "2006-01-02"
		default:
			return time.Time{}, false
		}
		t, err := time.Parse(layout, v)
		return t, err == nil
	}
	return time.Time{}, false
}
