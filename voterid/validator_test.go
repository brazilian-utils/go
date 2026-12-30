package voterid_test

import (
	"testing"

	"github.com/brazilian-utils/go/voterid"
)

var validationTests = []struct {
	input    string
	expected bool
}{
	// Valid voter IDs (from Python tests)
	{"217633460930", true},
	{"690847092828", true},
	{"163204010922", true},
	{"858224120973", true},
	{"149426030183", true},
	{"033568860230", true},

	// Valid voter IDs with formatting
	{"6908 4709 28 28", true},
	{"1632 0401 09 22", true},

	// Invalid: wrong length
	{"12345", false},
	{"123456789012345", false},
	{"", false},

	// Invalid: wrong check digits (from Python tests)
	{"123456789011", false},
	{"427503840223", false},
	{"427503840214", false},
	{"690847092827", false},
	{"163204010921", false},

	// Invalid: invalid federative union (00)
	{"123456780012", false},

	// Invalid: invalid federative union (29)
	{"123456782912", false},

	// Invalid: non-numeric
	{"abcd1234efgh", false},

	// Invalid: 13 digits, even for SP (01) and MG (02)
	{"3244567800167", false},
	{"7865793030175", false},
	{"2195408310272", false},
	{"0123456780312", false},

	// Leading zeros of the sequential number left out
	{"000010191", true},
	{"123450159", true},
	{"12345 01 59", true},
	{"1 2345 01 59", true},
	{"123 4567 01 91", true},
	{"10191", true},
	{"0191", false},

	// Any other character, or a separator inside a group
	{"ab102385010671", false},
	{"102385010671ab", false},
	{"1023_8501_06_71", false},
	{"1023(8501)0671", false},
	{"1234 5678 0 1 91", false},
	{" 1234.5678-01/91\n", true},
}

func TestIsValid(t *testing.T) {
	for _, test := range validationTests {
		result := voterid.IsValid(test.input)
		if result != test.expected {
			t.Errorf("IsValid(%q) = %v, expected %v", test.input, result, test.expected)
		}
	}
}

func BenchmarkIsValid(b *testing.B) {
	for i := 0; i < b.N; i++ {
		voterid.IsValid("690847092828")
	}
}
