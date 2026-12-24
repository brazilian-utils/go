package date_test

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/brazilian-utils/go/date"
)

// ConvertDateToText tests

var convertTests = []struct {
	input    interface{}
	expected string
}{
	// Months lowercase: they're common nouns in Portuguese orthography,
	// matching the LOA extenso convention (Lei 14.822/2024).
	{"01/01/2024", "primeiro de janeiro de dois mil e vinte e quatro"},
	{"15/06/1990", "quinze de junho de mil novecentos e noventa"},
	{"25/12/2000", "vinte e cinco de dezembro de dois mil"},
	{"02/03/1985", "dois de março de mil novecentos e oitenta e cinco"},
	{"31/07/2023", "trinta e um de julho de dois mil e vinte e três"},
	{"10/10/2010", "dez de outubro de dois mil e dez"},
	{"2024-12-25", "vinte e cinco de dezembro de dois mil e vinte e quatro"},

	// Invalid formats
	{"", ""},
	{"01-01-2024", ""},
	{"32/01/2024", ""},
	{"01/13/2024", ""},
	{"abc", ""},
	{"00/01/2024", ""},
	{"31/04/2024", ""},
	{"29/02/1900", ""},
	{"01/01/2024xyz", ""},

	{"01/01/0001", "primeiro de janeiro de um"},
	{"01/01/0000", ""},
	{"0000-01-01", ""},

	{d(2024, 12, 25), "vinte e cinco de dezembro de dois mil e vinte e quatro"},
	{d(-1, 1, 1), ""},
	{time.Time{}, ""},
	{20241225, ""},
	{nil, ""},
}

func TestConvertDateToText(t *testing.T) {
	for _, table := range convertTests {
		if res := date.ConvertDateToText(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var convertOptionsTests = []struct {
	opts     date.ConvertDateToTextOptions
	input    string
	expected string
}{
	{date.ConvertDateToTextOptions{Weekday: true}, "02/03/2024", "sábado, dois de março de dois mil e vinte e quatro"},
	{date.ConvertDateToTextOptions{Style: "month"}, "02/03/2024", "2 de março de 2024"},
	{date.ConvertDateToTextOptions{Style: "month"}, "01/01/2024", "1º de janeiro de 2024"},
	{date.ConvertDateToTextOptions{Style: "full"}, "01/01/2024", "primeiro de janeiro de dois mil e vinte e quatro"},
	{date.ConvertDateToTextOptions{Style: "month", Weekday: true}, "01/01/2024", "segunda-feira, 1º de janeiro de 2024"},
	{date.ConvertDateToTextOptions{Weekday: true}, "abc", ""},
}

func TestConvertDateToTextOptions(t *testing.T) {
	for _, table := range convertOptionsTests {
		if res := date.ConvertDateToText(table.input, table.opts); res != table.expected {
			t.Errorf("Failing for %v %+v \t Expected: %v | Received: %v", table.input, table.opts, table.expected, res)
		}
	}
}

// IsHoliday tests

func d(year, month, day int) time.Time {
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
}

var holidayTests = []struct {
	date     time.Time
	uf       string
	expected bool
}{
	// National fixed holidays
	{d(2024, 1, 1), "", true},   // New Year
	{d(2024, 4, 21), "", true},  // Tiradentes
	{d(2024, 5, 1), "", true},   // Labor Day
	{d(2024, 9, 7), "", true},   // Independence
	{d(2024, 10, 12), "", true}, // Nossa Senhora Aparecida
	{d(2024, 11, 2), "", true},  // Finados
	{d(2024, 11, 15), "", true}, // Republic
	{d(2024, 12, 25), "", true}, // Christmas

	// Not a holiday
	{d(2024, 1, 2), "", false},
	{d(2024, 6, 10), "", false},

	// Easter-based movable holidays for 2024 (Easter = March 31)
	{d(2024, 2, 12), "", true}, // Carnival Monday
	{d(2024, 2, 13), "", true}, // Carnival Tuesday
	{d(2024, 3, 29), "", true}, // Good Friday
	{d(2024, 5, 30), "", true}, // Corpus Christi

	// Consciência Negra as national (>= 2024)
	{d(2024, 11, 20), "", true},
	{d(2023, 11, 20), "", false}, // Before 2024, not national

	{d(2024, 3, 31), "", true},  // Easter
	{d(2024, 10, 6), "", true},  // Election day
	{d(2020, 10, 4), "", false}, // Moved by the pandemic...
	{d(2020, 11, 15), "", true}, // ...to this day

	// Only in the years of the law
	{d(1970, 10, 12), "", false},
	{d(1990, 11, 2), "", false},
	{d(1990, 11, 2), "GO", true},
	{d(2013, 12, 19), "PR", true},
	{d(2024, 12, 19), "PR", false},

	// Outside the supported years
	{d(1900, 1, 1), "", true},
	{d(1899, 12, 25), "", false},
	{d(2100, 1, 1), "", false},
	{time.Time{}, "", false},

	// The UF ignores case and surrounding whitespace
	{d(2024, 7, 9), " sp", true},

	// Moved to the next Sunday or to a long weekend
	{d(2025, 8, 11), "SC", false},
	{d(2025, 8, 17), "SC", true},
	{d(2023, 11, 30), "AL", false}, // Thursday
	{d(2023, 12, 1), "AL", true},
	{d(2021, 11, 29), "AL", true}, // the 30th is a Tuesday
	{d(2017, 3, 5), "PE", true},   // first Sunday of March

	// State holidays
	{d(2024, 7, 9), "SP", true},   // SP: Revolução Constitucionalista
	{d(2024, 7, 2), "BA", true},   // BA: Independência da Bahia
	{d(2024, 9, 20), "RS", true},  // RS: Revolução Farroupilha
	{d(2024, 4, 23), "RJ", true},  // RJ: São Jorge
	{d(2024, 12, 25), "RJ", true}, // National holiday checked with UF

	// State holiday not in another state
	{d(2024, 7, 9), "RJ", false},
	{d(2024, 3, 2), "SP", false},
}

func TestIsHoliday(t *testing.T) {
	for _, table := range holidayTests {
		result := date.IsHoliday(date.IsHolidayOptions{Date: table.date, UF: table.uf})
		if result != table.expected {
			t.Errorf("Failing for %v uf=%v \t Expected: %v | Received: %v", table.date.Format("2006-01-02"), table.uf, table.expected, result)
		}
	}
}

func TestIsHolidayInvalidUF(t *testing.T) {
	for _, opts := range []date.IsHolidayOptions{
		{Date: d(2024, 1, 1), UF: "XX"},
		{Date: d(2024, 1, 1), UF: " "},
		{Date: d(2024, 1, 1), HasUF: true},
	} {
		if date.IsHoliday(opts) {
			t.Errorf("Expected false for %+v: the UF is not a state code", opts)
		}
	}
}

func TestIsHolidayNoOptions(t *testing.T) {
	if date.IsHoliday() {
		t.Error("Expected false when no options are given")
	}
}

func TestIsBusinessDay(t *testing.T) {
	if !date.IsBusinessDay(d(2024, 1, 2)) {
		t.Error("Expected 2024-01-02 (Tuesday) to be a business day")
	}
	if date.IsBusinessDay(d(2024, 1, 1)) {
		t.Error("Expected 2024-01-01 (New Year) to not be a business day")
	}
	if date.IsBusinessDay(d(2024, 1, 6)) {
		t.Error("Expected 2024-01-06 (Saturday) to not be a business day")
	}
	saturday := date.BusinessDayOptions{IncludeSaturday: true}
	if !date.IsBusinessDay(d(2024, 1, 6), saturday) {
		t.Error("Expected 2024-01-06 (Saturday) to be a business day when Saturdays count")
	}
	if date.IsBusinessDay(d(2024, 1, 7), saturday) || date.IsBusinessDay(d(2024, 11, 2), saturday) {
		t.Error("Expected a Sunday and a holiday on a Saturday to not be business days")
	}
	if date.IsBusinessDay(d(2024, 7, 9), date.BusinessDayOptions{UF: " sp "}) {
		t.Error("Expected 2024-07-09 to not be a business day in SP")
	}
	if date.IsBusinessDay(d(2100, 1, 4)) || date.IsBusinessDay(time.Time{}) {
		t.Error("Expected false outside the years 1900-2099")
	}
	// Carnival Monday 2024-02-12 is optional: business day when excluded.
	no := false
	if !date.IsBusinessDay(d(2024, 2, 12), date.BusinessDayOptions{IncludeOptionalHolidays: &no}) {
		t.Error("Expected Carnival Monday to be a business day when optional holidays are excluded")
	}
	// Corpus Christi is a state holiday in DF.
	if date.IsBusinessDay(d(2024, 5, 30), date.BusinessDayOptions{IncludeOptionalHolidays: &no, UF: "DF"}) {
		t.Error("Expected Corpus Christi to not be a business day in DF")
	}
}

func TestBusinessDaysInvalidUF(t *testing.T) {
	for _, opts := range []date.BusinessDayOptions{{UF: "XX"}, {UF: "S P"}, {HasUF: true}} {
		if date.IsBusinessDay(d(2024, 7, 10), opts) {
			t.Errorf("Expected IsBusinessDay to be false for %+v", opts)
		}
		if res := date.AddBusinessDays(d(2024, 1, 5), 1, opts); res != nil {
			t.Errorf("Expected AddBusinessDays to be nil for %+v, got %v", opts, res)
		}
		if res := date.SubBusinessDays(d(2024, 1, 5), 1, opts); res != nil {
			t.Errorf("Expected SubBusinessDays to be nil for %+v, got %v", opts, res)
		}
		if res := date.DifferenceInBusinessDays(d(2024, 1, 3), d(2024, 1, 2), opts); res != nil {
			t.Errorf("Expected DifferenceInBusinessDays to be nil for %+v, got %v", opts, *res)
		}
	}
}

func TestAddBusinessDays(t *testing.T) {
	// 2024-01-01 is a holiday; adding 1 business day should land on 01-02.
	result := date.AddBusinessDays(d(2024, 1, 1), 1)
	if result == nil || !result.Equal(d(2024, 1, 2)) {
		t.Errorf("Expected 2024-01-02, got %v", result)
	}

	zero := date.AddBusinessDays(d(2024, 1, 6), 0)
	if zero == nil || !zero.Equal(d(2024, 1, 6)) {
		t.Errorf("Expected amount=0 to return the same date, got %v", zero)
	}

	if res := date.AddBusinessDays(d(2024, 1, 8), 6, date.BusinessDayOptions{IncludeSaturday: true}); res == nil || !res.Equal(d(2024, 1, 15)) {
		t.Errorf("Expected 2024-01-15 with Saturdays, got %v", res)
	}
	for _, res := range []*time.Time{
		date.AddBusinessDays(d(2099, 12, 31), 1),
		date.AddBusinessDays(d(1900, 1, 2), -1),
		date.AddBusinessDays(d(2150, 1, 1), 0),
		date.AddBusinessDays(d(2024, 1, 1), math.MaxInt),
		date.SubBusinessDays(d(2024, 1, 1), math.MinInt),
	} {
		if res != nil {
			t.Errorf("Expected nil outside the years 1900-2099, got %v", res)
		}
	}
}

func TestAddBusinessDaysKeepsTheClock(t *testing.T) {
	saoPaulo, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Skip(err)
	}
	apia, err := time.LoadLocation("Pacific/Apia")
	if err != nil {
		t.Skip(err)
	}
	tests := []struct {
		date     time.Time
		amount   int
		opts     date.BusinessDayOptions
		expected time.Time
	}{
		// Over a midnight that does not exist (2018-11-04, a Sunday)
		{time.Date(2018, 11, 1, 0, 0, 0, 0, saoPaulo), 2, date.BusinessDayOptions{}, time.Date(2018, 11, 6, 0, 0, 0, 0, saoPaulo)},
		// To a time that does not exist (the clock jumps from 0:00 to 1:00)
		{time.Date(1985, 11, 1, 0, 30, 0, 0, saoPaulo), 1, date.BusinessDayOptions{IncludeSaturday: true}, time.Date(1985, 11, 2, 1, 30, 0, 0, saoPaulo)},
		// Over a day that does not exist (2011-12-30, a Friday)
		{time.Date(2011, 12, 29, 15, 4, 5, 6, apia), 1, date.BusinessDayOptions{}, time.Date(2012, 1, 2, 15, 4, 5, 6, apia)},
	}
	for _, table := range tests {
		if res := date.AddBusinessDays(table.date, table.amount, table.opts); res == nil || !res.Equal(table.expected) {
			t.Errorf("Failing for %v + %d \t Expected: %v | Received: %v", table.date, table.amount, table.expected, res)
		}
	}
}

func TestSubBusinessDays(t *testing.T) {
	result := date.SubBusinessDays(d(2024, 1, 2), 1)
	if result == nil || !result.Equal(d(2023, 12, 29)) {
		t.Errorf("Expected 2023-12-29, got %v", result)
	}
}

func TestDifferenceInBusinessDays(t *testing.T) {
	diff := date.DifferenceInBusinessDays(d(2024, 1, 8), d(2024, 1, 1))
	if diff == nil {
		t.Fatal("Expected non-nil difference")
	}
	// Business days from 2024-01-01 (holiday) to 2024-01-08 exclusive:
	// 01-02, 01-03, 01-04, 01-05 = 4
	if *diff != 4 {
		t.Errorf("Expected 4, got %v", *diff)
	}

	same := date.DifferenceInBusinessDays(d(2024, 1, 1), d(2024, 1, 1))
	if same == nil || *same != 0 {
		t.Errorf("Expected 0 for the same date, got %v", same)
	}

	// earlierDate is the one counted, also when it comes last.
	reversed := date.DifferenceInBusinessDays(d(2024, 1, 1), d(2024, 1, 8))
	if reversed == nil || *reversed != -5 {
		t.Errorf("Expected -5 for the reversed dates, got %v", reversed)
	}
	saturdays := date.DifferenceInBusinessDays(d(2024, 1, 8), d(2024, 1, 1), date.BusinessDayOptions{IncludeSaturday: true})
	if saturdays == nil || *saturdays != 5 {
		t.Errorf("Expected 5 with Saturdays, got %v", saturdays)
	}
	if res := date.DifferenceInBusinessDays(d(2100, 1, 5), d(2099, 12, 1)); res != nil {
		t.Errorf("Expected nil outside the years 1900-2099, got %v", *res)
	}
}

func TestGetHolidays(t *testing.T) {
	holidays := date.GetHolidays(2024)
	if len(holidays) == 0 {
		t.Fatal("Expected a non-empty holiday list for 2024")
	}
	for i := 1; i < len(holidays); i++ {
		if holidays[i].Date.Before(holidays[i-1].Date) {
			t.Errorf("Expected holidays sorted by date, got %v before %v", holidays[i].Date, holidays[i-1].Date)
		}
	}

	if len(date.GetHolidays(1899)) != 0 {
		t.Error("Expected empty list for a year before 1900")
	}
}

func TestGetHolidaysNational(t *testing.T) {
	expected := []string{
		"2024-01-01 national Ano novo",
		"2024-02-12 optional Carnaval (segunda-feira)",
		"2024-02-13 optional Carnaval (terça-feira)",
		"2024-03-29 national Sexta-feira Santa",
		"2024-03-31 religious Páscoa",
		"2024-04-21 national Tiradentes",
		"2024-05-01 national Dia do trabalhador",
		"2024-05-30 optional Corpus Christi",
		"2024-09-07 national Independência do Brasil",
		"2024-10-06 national Eleições (primeiro turno)",
		"2024-10-12 national Nossa Senhora Aparecida",
		"2024-11-02 national Finados",
		"2024-11-15 national Proclamação da República",
		"2024-11-20 national Dia da Consciência Negra",
		"2024-12-25 national Natal",
	}
	res := []string{}
	for _, h := range date.GetHolidays(2024) {
		res = append(res, h.Date.Format("2006-01-02")+" "+h.Type+" "+h.Name)
	}
	if !reflect.DeepEqual(res, expected) {
		t.Errorf("Expected: %v | Received: %v", expected, res)
	}
}

func TestGetHolidaysState(t *testing.T) {
	national := len(date.GetHolidays(2024))
	for _, uf := range []string{"SP", " sp "} {
		found := false
		res := date.GetHolidays(2024, uf)
		for _, h := range res {
			found = found || h.Name == "Revolução Constitucionalista" && h.Type == "state" && h.Date.Equal(d(2024, 7, 9))
		}
		if !found || len(res) != national+1 {
			t.Errorf("Unexpected holidays for %q: %v", uf, res)
		}
	}

	// A state holiday takes the place of the national one of the same name.
	for _, h := range date.GetHolidays(2024, "DF") {
		if h.Name == "Corpus Christi" && h.Type != "state" {
			t.Errorf("Expected Corpus Christi to be a state holiday in DF, got %v", h.Type)
		}
	}

	for _, uf := range []string{"XX", "", "   ", "S P"} {
		if res := date.GetHolidays(2024, uf); res == nil || len(res) != 0 {
			t.Errorf("Expected an empty list for %q, got %v", uf, res)
		}
	}
}
