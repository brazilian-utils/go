package legalprocess_test

import (
	"reflect"
	"testing"

	"github.com/brazilian-utils/go/legalprocess"
)

var getInfoTests = []struct {
	input    string
	expected *legalprocess.Info
}{
	{"0002080-25.2012.5.15.0049", &legalprocess.Info{SequentialNumber: "0002080", CheckDigits: "25", Year: 2012, Segment: "labor", SegmentCode: "5", TribunalCode: "15", OriginUnit: "0049"}},
	{"0000100-23.2008.8.28.0000", nil},
	{"", nil},
	{"0000100-85.2008.1.00.0000", &legalprocess.Info{SequentialNumber: "0000100", CheckDigits: "85", Year: 2008, Segment: "supreme-federal-court", SegmentCode: "1", TribunalCode: "00", OriginUnit: "0000"}},
	{"0000100", nil},
	{"0000", nil},
	{"0000100-04.2008.2.00.0000", &legalprocess.Info{SequentialNumber: "0000100", CheckDigits: "04", Year: 2008, Segment: "national-council-of-justice", SegmentCode: "2", TribunalCode: "00", OriginUnit: "0000"}},
	{"0000100-20.2008.3.00.0000", &legalprocess.Info{SequentialNumber: "0000100", CheckDigits: "20", Year: 2008, Segment: "superior-court-of-justice", SegmentCode: "3", TribunalCode: "00", OriginUnit: "0000"}},
	{"0000100-09.2008.4.01.0000", &legalprocess.Info{SequentialNumber: "0000100", CheckDigits: "09", Year: 2008, Segment: "federal", SegmentCode: "4", TribunalCode: "01", OriginUnit: "0000"}},
	{"0002080", nil},
	{"0049", nil},
	{"0000100-18.2008.6.27.0000", &legalprocess.Info{SequentialNumber: "0000100", CheckDigits: "18", Year: 2008, Segment: "electoral", SegmentCode: "6", TribunalCode: "27", OriginUnit: "0000"}},
	{"0000100-51.2008.7.12.0000", &legalprocess.Info{SequentialNumber: "0000100", CheckDigits: "51", Year: 2008, Segment: "military", SegmentCode: "7", TribunalCode: "12", OriginUnit: "0000"}},
	{"0000100-73.2008.8.01.0000", &legalprocess.Info{SequentialNumber: "0000100", CheckDigits: "73", Year: 2008, Segment: "state", SegmentCode: "8", TribunalCode: "01", OriginUnit: "0000"}},
	{"0000100-93.2008.9.26.0000", &legalprocess.Info{SequentialNumber: "0000100", CheckDigits: "93", Year: 2008, Segment: "state-military", SegmentCode: "9", TribunalCode: "26", OriginUnit: "0000"}},
	{"00020802520125150049", &legalprocess.Info{SequentialNumber: "0002080", CheckDigits: "25", Year: 2012, Segment: "labor", SegmentCode: "5", TribunalCode: "15", OriginUnit: "0049"}},
	{"0002080/25.2012.5.15.0049", &legalprocess.Info{SequentialNumber: "0002080", CheckDigits: "25", Year: 2012, Segment: "labor", SegmentCode: "5", TribunalCode: "15", OriginUnit: "0049"}},
	{"0002080-25.2012.515.0049", &legalprocess.Info{SequentialNumber: "0002080", CheckDigits: "25", Year: 2012, Segment: "labor", SegmentCode: "5", TribunalCode: "15", OriginUnit: "0049"}},
	{" 0002080-25.2012.5.15.0049\\n", nil},
	{"0000100-68.2008.4.06.0000", &legalprocess.Info{SequentialNumber: "0000100", CheckDigits: "68", Year: 2008, Segment: "federal", SegmentCode: "4", TribunalCode: "06", OriginUnit: "0000"}},
	{"0000100-31.2008.4.90.0000", &legalprocess.Info{SequentialNumber: "0000100", CheckDigits: "31", Year: 2008, Segment: "federal", SegmentCode: "4", TribunalCode: "90", OriginUnit: "0000"}},
	{"0000100-47.2008.5.90.0000", &legalprocess.Info{SequentialNumber: "0000100", CheckDigits: "47", Year: 2008, Segment: "labor", SegmentCode: "5", TribunalCode: "90", OriginUnit: "0000"}},
	{"0000100-52.2008.5.00.0000", &legalprocess.Info{SequentialNumber: "0000100", CheckDigits: "52", Year: 2008, Segment: "labor", SegmentCode: "5", TribunalCode: "00", OriginUnit: "0000"}},
	{"0000100-68.2008.6.00.0000", &legalprocess.Info{SequentialNumber: "0000100", CheckDigits: "68", Year: 2008, Segment: "electoral", SegmentCode: "6", TribunalCode: "00", OriginUnit: "0000"}},
	{"0000100-84.2008.7.00.0000", &legalprocess.Info{SequentialNumber: "0000100", CheckDigits: "84", Year: 2008, Segment: "military", SegmentCode: "7", TribunalCode: "00", OriginUnit: "0000"}},
	{"0000100-56.2008.9.13.0000", &legalprocess.Info{SequentialNumber: "0000100", CheckDigits: "56", Year: 2008, Segment: "state-military", SegmentCode: "9", TribunalCode: "13", OriginUnit: "0000"}},
	{"0000100-34.2008.9.21.0000", &legalprocess.Info{SequentialNumber: "0000100", CheckDigits: "34", Year: 2008, Segment: "state-military", SegmentCode: "9", TribunalCode: "21", OriginUnit: "0000"}},
	{"0002080-26.2012.5.15.0049", nil},
	{"0000100-68.2008.4.07.0000", nil},
	{"0002080252012515004", nil},
	{"000208025201251500490", nil},
	{"ab00020802520125150049", nil},
	{"0002080_25.2012.5.15.0049", nil},
	{" ", nil},
}

func TestGetInfo(t *testing.T) {
	for _, table := range getInfoTests {
		if res := legalprocess.GetInfo(table.input); !reflect.DeepEqual(res, table.expected) {
			t.Errorf("Failing for %q \t Expected: %+v | Received: %+v", table.input, table.expected, res)
		}
	}
}
