package date

import (
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/brazilian-utils/go/helpers"
)

// minYear and maxYear bound every date/business-day calculation in this
// package, per the shared brazilian-utils contract.
const minYear = 1900
const maxYear = 2099

var validUFs = []string{
	"AC", "AL", "AP", "AM", "BA", "CE", "DF", "ES", "GO",
	"MA", "MT", "MS", "MG", "PA", "PB", "PR", "PE", "PI",
	"RJ", "RN", "RS", "RO", "RR", "SC", "SP", "SE", "TO",
}

// readUF reads the UF of an options struct, ignoring case and surrounding
// whitespace. An empty one is an omitted one unless given says otherwise.
// The second result is false for a value that is not a state code.
func readUF(uf string, given bool) (string, bool) {
	if uf == "" && !given {
		return "", true
	}
	uf = strings.ToUpper(helpers.TrimSpace(uf))
	return uf, slices.Contains(validUFs, uf)
}

func isSupportedYear(year int) bool {
	return year >= minYear && year <= maxYear
}

// computeEaster calculates the date of Easter Sunday for a given year
// using the Anonymous Gregorian algorithm (Computus).
func computeEaster(year int) time.Time {
	a := year % 19
	b := year / 100
	c := year % 100
	d := b / 4
	e := b % 4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i := c / 4
	k := c % 4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	month := (h + l - 7*m + 114) / 31
	day := ((h + l - 7*m + 114) % 31) + 1

	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
}

// inYear returns the date of the holiday in a year; false when it was not a
// holiday in that year.
func (r holidayRule) inYear(year int) (time.Time, bool) {
	if year < r.since || r.until != 0 && year >= r.until {
		return time.Time{}, false
	}

	var date time.Time
	switch {
	case r.firstSundayOf != 0:
		date = firstSunday(year, r.firstSundayOf)
	case r.day != 0:
		date = time.Date(year, r.month, r.day, 0, 0, 0, 0, time.UTC)
	default:
		date = computeEaster(year).AddDate(0, 0, r.easterOffset)
	}

	weekday := date.Weekday()
	switch {
	case r.toNextSunday:
		date = nextSunday(date)
	case r.toLongWeekend && weekday == time.Tuesday:
		date = date.AddDate(0, 0, -1)
	case r.toLongWeekend && weekday == time.Thursday:
		date = date.AddDate(0, 0, 1)
	}
	return date, true
}

// nextSunday returns the date itself when it is a Sunday.
func nextSunday(date time.Time) time.Time {
	return date.AddDate(0, 0, (7-int(date.Weekday()))%7)
}

func firstSunday(year int, month time.Month) time.Time {
	return nextSunday(time.Date(year, month, 1, 0, 0, 0, 0, time.UTC))
}

// Holiday describes a single Brazilian holiday, as returned by GetHolidays.
type Holiday struct {
	Name string
	Date time.Time
	Type string // "national", "state", "optional" or "religious"
}

// holidaysOf lists the national holidays of a year and, unless uf is empty,
// those of the state, sorted by date.
func holidaysOf(year int, uf string) []Holiday {
	holidays := []Holiday{}
	add := func(rules []holidayRule, defaultType string) {
		for _, r := range rules {
			date, ok := r.inYear(year)
			if !ok {
				continue
			}
			holiday := Holiday{Name: r.name, Date: date, Type: r.typ}
			if holiday.Type == "" {
				holiday.Type = defaultType
			}
			same := slices.IndexFunc(holidays, func(h Holiday) bool {
				return h.Name == holiday.Name && h.Date.Equal(date)
			})
			if same >= 0 {
				holidays[same] = holiday
			} else {
				holidays = append(holidays, holiday)
			}
		}
	}

	add(fixedHolidays, "national")
	if year >= electionSinceYear && year%2 == 0 {
		date := firstSunday(year, time.October)
		if year == 2020 {
			date = time.Date(year, time.November, 15, 0, 0, 0, 0, time.UTC)
		}
		holidays = append(holidays, Holiday{Name: electionHolidayName, Date: date, Type: "national"})
	}
	add(movableHolidays, "national")
	add(stateHolidays[uf], "state")

	sort.SliceStable(holidays, func(i, j int) bool {
		return holidays[i].Date.Before(holidays[j].Date)
	})
	return holidays
}

// GetHolidays returns the Brazilian holidays of a year, sorted by date: the
// national ones when stateCode is omitted, plus those of one state
// otherwise. The stateCode ignores case and surrounding whitespace. Returns
// an empty list when year is outside 1900-2099 or stateCode is not a state
// code.
func GetHolidays(year int, stateCode ...string) []Holiday {
	uf := ""
	if len(stateCode) > 0 {
		uf = stateCode[0]
	}
	uf, ok := readUF(uf, len(stateCode) > 0)
	if !ok || !isSupportedYear(year) {
		return []Holiday{}
	}
	return holidaysOf(year, uf)
}

// IsHolidayOptions carries the date to check and, optionally, a state (UF)
// whose holidays also count.
type IsHolidayOptions struct {
	Date time.Time
	// UF ignores case and surrounding whitespace.
	UF string
	// HasUF distinguishes an explicit UF: "", which is rejected, from
	// "unset".
	HasUF bool
}

// IsHoliday checks whether a given date is a Brazilian holiday, optional
// and religious ones included. Returns false when the options are omitted,
// the date is missing (zero value) or outside the years 1900-2099, or UF is
// not a state code.
func IsHoliday(opts ...IsHolidayOptions) bool {
	if len(opts) == 0 {
		return false
	}
	date := opts[0].Date
	uf, ok := readUF(opts[0].UF, opts[0].HasUF)
	if !ok || !isSupportedYear(date.Year()) {
		return false
	}
	return slices.ContainsFunc(holidaysOf(date.Year(), uf), func(h Holiday) bool {
		return isSameDay(h.Date, date)
	})
}

func isSameDay(a, b time.Time) bool {
	return a.Month() == b.Month() && a.Day() == b.Day() && a.Year() == b.Year()
}

// BusinessDayOptions controls the business-day calculations.
type BusinessDayOptions struct {
	// IncludeOptionalHolidays counts the optional holidays (Carnaval,
	// Corpus Christi) as non-business days, the default; set it to a false
	// pointer to leave them out.
	IncludeOptionalHolidays *bool
	// IncludeSaturday counts a Saturday that is not a holiday as a business
	// day.
	IncludeSaturday bool
	// UF adds one state's holidays, ignoring case and surrounding
	// whitespace. One that is not a state code is rejected.
	UF string
	// HasUF distinguishes an explicit UF: "", which is rejected, from
	// "unset".
	HasUF bool
}

// calendar tells the business days under some options, keeping the holidays
// of the last year asked for.
type calendar struct {
	uf              string
	skipOptional    bool
	includeSaturday bool
	year            int
	holidays        []Holiday
}

// newCalendar returns false when the UF is not a state code.
func newCalendar(opts []BusinessDayOptions) (*calendar, bool) {
	if len(opts) == 0 {
		return &calendar{}, true
	}
	o := opts[0]
	uf, ok := readUF(o.UF, o.HasUF)
	return &calendar{
		uf:              uf,
		skipOptional:    o.IncludeOptionalHolidays != nil && !*o.IncludeOptionalHolidays,
		includeSaturday: o.IncludeSaturday,
	}, ok
}

func (c *calendar) isBusinessDay(date time.Time) bool {
	switch date.Weekday() {
	case time.Sunday:
		return false
	case time.Saturday:
		if !c.includeSaturday {
			return false
		}
	}
	if date.Year() != c.year {
		c.year = date.Year()
		c.holidays = holidaysOf(c.year, c.uf)
	}
	return !slices.ContainsFunc(c.holidays, func(h Holiday) bool {
		return isSameDay(h.Date, date) && !(c.skipOptional && h.Type == "optional")
	})
}

// IsBusinessDay checks whether a date is a Brazilian business day (dia
// útil): not a Sunday, a holiday or, unless the options say otherwise, a
// Saturday. Returns false for a year outside 1900-2099 or a UF that is not
// a state code.
func IsBusinessDay(value time.Time, opts ...BusinessDayOptions) bool {
	c, ok := newCalendar(opts)
	return ok && isSupportedYear(value.Year()) && c.isBusinessDay(value)
}

// calendarDay returns the midnight, in UTC, of the day a time falls on in
// its own location. Walking these days never meets a daylight saving jump.
func calendarDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// existsIn tells whether a location has the day: a few skipped one when they
// crossed the International Date Line.
func existsIn(day time.Time, loc *time.Location) bool {
	noon := time.Date(day.Year(), day.Month(), day.Day(), 12, 0, 0, 0, loc)
	return noon.Day() == day.Day()
}

// withClock returns the day at the time of day and in the location of clock.
// A time the day does not have, for a daylight saving jump, moves forward by
// the length of the jump.
func withClock(day, clock time.Time) time.Time {
	in := func(loc *time.Location) time.Time {
		return time.Date(day.Year(), day.Month(), day.Day(),
			clock.Hour(), clock.Minute(), clock.Second(), clock.Nanosecond(), loc)
	}
	result := in(clock.Location())
	if result.Hour() == clock.Hour() && result.Minute() == clock.Minute() {
		return result
	}
	_, offset := result.Add(-24 * time.Hour).Zone()
	return in(time.UTC).Add(-time.Duration(offset) * time.Second).In(clock.Location())
}

// AddBusinessDays adds a number of Brazilian business days to a date,
// skipping weekends and holidays and keeping the time of day; a negative
// amount walks backwards and 0 returns the same date. Returns nil for a date
// or a result outside the years 1900-2099, or a UF that is not a state code.
func AddBusinessDays(date time.Time, amount int, opts ...BusinessDayOptions) *time.Time {
	c, ok := newCalendar(opts)
	if !ok || !isSupportedYear(date.Year()) {
		return nil
	}
	if amount == 0 {
		return &date
	}

	step := 1
	if amount < 0 {
		step = -1
	}
	for day := calendarDay(date).AddDate(0, 0, step); isSupportedYear(day.Year()); day = day.AddDate(0, 0, step) {
		if !existsIn(day, date.Location()) || !c.isBusinessDay(day) {
			continue
		}
		amount -= step
		if amount == 0 {
			result := withClock(day, date)
			return &result
		}
	}
	return nil
}

// SubBusinessDays subtracts a number of Brazilian business days from a
// date: the same as AddBusinessDays with the opposite amount.
func SubBusinessDays(date time.Time, amount int, opts ...BusinessDayOptions) *time.Time {
	return AddBusinessDays(date, -amount, opts...)
}

// DifferenceInBusinessDays counts the Brazilian business days between two
// dates: laterDate is never counted, earlierDate is counted when it is a
// business day. The count is negative when laterDate comes first. Returns
// nil when either date is outside the years 1900-2099 or the UF is not a
// state code.
func DifferenceInBusinessDays(laterDate, earlierDate time.Time, opts ...BusinessDayOptions) *int {
	c, ok := newCalendar(opts)
	if !ok || !isSupportedYear(laterDate.Year()) || !isSupportedYear(earlierDate.Year()) {
		return nil
	}

	later := calendarDay(laterDate)
	earlier := calendarDay(earlierDate)
	step := 1
	if later.Before(earlier) {
		step = -1
	}

	count := 0
	for day := earlier; !day.Equal(later); day = day.AddDate(0, 0, step) {
		if existsIn(day, earlierDate.Location()) && c.isBusinessDay(day) {
			count += step
		}
	}
	return &count
}
