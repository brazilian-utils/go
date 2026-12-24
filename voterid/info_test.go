package voterid_test

import (
	"reflect"
	"testing"

	"github.com/brazilian-utils/go/voterid"
)

func str(s string) *string { return &s }

var getInfoTests = []struct {
	input    string
	expected *voterid.Info
}{
	{"1023 8501 06 71", &voterid.Info{SequentialNumber: "10238501", FederativeUnion: "06", StateCode: str("PR"), CheckDigits: "71"}},
	{"000000002801", &voterid.Info{SequentialNumber: "00000000", FederativeUnion: "28", StateCode: nil, CheckDigits: "01"}},
	{"123456780124", nil},
	{"", nil},
	{"102385010671", &voterid.Info{SequentialNumber: "10238501", FederativeUnion: "06", StateCode: str("PR"), CheckDigits: "71"}},
	{"10238501", nil},
	{"123456780191", &voterid.Info{SequentialNumber: "12345678", FederativeUnion: "01", StateCode: str("SP"), CheckDigits: "91"}},
	{" 1234 5678 01 91\\n", nil},
	{"1234.5678-01/91", &voterid.Info{SequentialNumber: "12345678", FederativeUnion: "01", StateCode: str("SP"), CheckDigits: "91"}},
	{"12345678", nil},
	{"00012345", nil},
	{"000123450159", &voterid.Info{SequentialNumber: "00012345", FederativeUnion: "01", StateCode: str("SP"), CheckDigits: "59"}},
	{"123450159", &voterid.Info{SequentialNumber: "00012345", FederativeUnion: "01", StateCode: str("SP"), CheckDigits: "59"}},
	{"12345 01 59", &voterid.Info{SequentialNumber: "00012345", FederativeUnion: "01", StateCode: str("SP"), CheckDigits: "59"}},
	{"12340639", &voterid.Info{SequentialNumber: "00001234", FederativeUnion: "06", StateCode: str("PR"), CheckDigits: "39"}},
	{"00001234", nil},
	{"000000000116", &voterid.Info{SequentialNumber: "00000000", FederativeUnion: "01", StateCode: str("SP"), CheckDigits: "16"}},
	{"00000000", nil},
	{"122844", &voterid.Info{SequentialNumber: "00000012", FederativeUnion: "28", StateCode: nil, CheckDigits: "44"}},
	{"00000012", nil},
	{"123456780013", nil},
	{"123456782913", nil},
	{"1234567880191", nil},
	{"0191", nil},
	{"ab102385010671", nil},
	{"1023_8501_06_71", nil},
}

func TestGetInfo(t *testing.T) {
	for _, table := range getInfoTests {
		if res := voterid.GetInfo(table.input); !reflect.DeepEqual(res, table.expected) {
			t.Errorf("Failing for %q \t Expected: %+v | Received: %+v", table.input, table.expected, res)
		}
	}
}
