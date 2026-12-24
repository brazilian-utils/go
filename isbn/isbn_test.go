package isbn_test

import (
	"reflect"
	"testing"

	"github.com/brazilian-utils/go/isbn"
)

var formatTests = []struct {
	input    string
	expected string
}{
	{"9788533302273", "978-85-333-0227-3"},
	{"9786589999010", "978-65-89999-01-0"},
	{"9780306406157", "978-0-306-40615-7"},
	{"9789295055124", "978-92-95055-12-4"},
	{"978853330227", ""},
	{"9788533302274", ""},
	{"", ""},
	{"9786503000006", ""},
	{"979-10-90636-07-1", "979-10-90636-07-1"},
	{"ISBN 978 85 333 0227 3", ""},
	{"978 85 333 0227 3", "978-85-333-0227-3"},
	{"978.85.333.0227.3", "978-85-333-0227-3"},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := isbn.Format(table.input); res != table.expected {
			t.Errorf("Failing for %q \t Expected: %q | Received: %q", table.input, table.expected, res)
		}
	}
}

var parseTests = []struct {
	input    string
	expected string
}{
	{"ISBN-13: 978-85-333-0227-3", "1397885333022"},
	{"978-85-333-0227-3", "9788533302273"},
	{"978 85 333 0227 3", "9788533302273"},
	{"ISBN 978-85-333-0227-3", "9788533302273"},
	{"isbn-13 9788533302273", "1397885333022"},
	{"97885333022731234", "9788533302273"},
	{"978-85", "97885"},
	{"", ""},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := isbn.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %q \t Expected: %q | Received: %q", table.input, table.expected, res)
		}
	}
}

var isValidTests = []struct {
	input    string
	expected bool
}{
	{"ISBN 978-65-89999-01-0", false},
	{"8533302274", false},
	{"9790260000438", false},
	{"978-65-89999-01-3", false},
	{"9776589999014", false},
	{"979-0-2600-0043-8", false},
	{"979 0 2600 0043 8", false},
	{"9798886450026", true},
	{"9789295055124", true},
	{"978-92-95055-12-4", true},
	{"978-85-333-0227-3", true},
	{"979-10-90636-07-1", true},
	{"ISBN-13: 978-85-333-0227-3", false},
	{"isbn 9788533302273", false},
	{" ISBN:9788533302273 ", false},
	{"978 85 333 0227 3", true},
	{"9-7-8-8-5-3-3-3-0-2-2-7-3", true},
	{"9x788533302273", false},
	{"978-85-333-0227-4", false},
	{"85-333-0227-6", false},
	{"030640615X", false},
	{"978--85-333-0227-3", true},
	{"-978-85-333-0227-3", false},
	{"978-85-333-0227-3-", false},
	{"978.85.333.0227.3", true},
	{"978853330227", false},
	{"97885333022730", false},
	{"", false},
	{"ISBN", false},
	{"9786503000006", true},
	{" 9788533302273 ", true},
	{"9 788533302273", true},
	{"97x88533302273", false},
	{"978/8533302273", true},
	{"978_85_333_0227_3", false},
	{"0306406152", false},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := isbn.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %q \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var getInfoTests = []struct {
	input    string
	expected *isbn.Info
}{
	{"ISBN 978-65-89999-01-0", nil},
	{"9788533302273", &isbn.Info{ISBN: "9788533302273", Prefix: "978", RegistrationGroup: "85", Registrant: "333", Publication: "0227", CheckDigit: 3, Agency: "Brazil", IsBrazilian: true}},
	{"9788519999992", &isbn.Info{ISBN: "9788519999992", Prefix: "978", RegistrationGroup: "85", Registrant: "19", Publication: "99999", CheckDigit: 2, Agency: "Brazil", IsBrazilian: true}},
	{"9788520000007", &isbn.Info{ISBN: "9788520000007", Prefix: "978", RegistrationGroup: "85", Registrant: "200", Publication: "0000", CheckDigit: 7, Agency: "Brazil", IsBrazilian: true}},
	{"9789295055124", &isbn.Info{ISBN: "9789295055124", Prefix: "978", RegistrationGroup: "92", Registrant: "95055", Publication: "12", CheckDigit: 4, Agency: "International NGO Publishers and EU Organizations", IsBrazilian: false}},
	{"9780306406157", &isbn.Info{ISBN: "9780306406157", Prefix: "978", RegistrationGroup: "0", Registrant: "306", Publication: "40615", CheckDigit: 7, Agency: "English language", IsBrazilian: false}},
	{"979-10-90636-07-1", &isbn.Info{ISBN: "9791090636071", Prefix: "979", RegistrationGroup: "10", Registrant: "90636", Publication: "07", CheckDigit: 1, Agency: "France", IsBrazilian: false}},
	{"9790000000001", nil},
	{"9786503000006", nil},
	{"9789680000005", nil},
	{"9789680100002", &isbn.Info{ISBN: "9789680100002", Prefix: "978", RegistrationGroup: "968", Registrant: "01", Publication: "0000", CheckDigit: 2, Agency: "Mexico", IsBrazilian: false}},
	{"9788533302274", nil},
	{"8533302276", nil},
	{"", nil},
	{"978-65-89999-01-0", &isbn.Info{ISBN: "9786589999010", Prefix: "978", RegistrationGroup: "65", Registrant: "89999", Publication: "01", CheckDigit: 0, Agency: "Brazil", IsBrazilian: true}},
}

func TestGetInfo(t *testing.T) {
	for _, table := range getInfoTests {
		if res := isbn.GetInfo(table.input); !reflect.DeepEqual(res, table.expected) {
			t.Errorf("Failing for %q \t Expected: %+v | Received: %+v", table.input, table.expected, res)
		}
	}
}
