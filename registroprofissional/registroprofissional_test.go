package registroprofissional_test

import (
	"testing"

	"github.com/brazilian-utils/go/registroprofissional"
)

var tests = []struct {
	value    string
	council  string
	state    string
	expected bool
}{
	{"123456/SP", "OAB", "", true},
	{"123456-SP", "OAB", "", true},
	{"123456/SP", "OAB", "SP", true},
	{"123456/SP", "OAB", "RJ", false},
	{"12345/RJ", "CRM", "", true},
	{"12/RJ", "CRM", "", false}, // too short
	{"123/SC", "CRO", "", true},
	{"06/12345", "CRP", "", true},
	{"25/12345", "CRP", "", false}, // region out of range
	{"00/12345", "CRP", "", false},
	{"SP-123456/O-3", "CRC", "", true},
	{"SP-123456/P-3", "CRC", "", true},
	{"sp-123456/o-3", "CRC", "", true},
	{"SP-123456/O-3-T-MG", "CRC", "", true},
	{"SP-123456/O-3", "CRC", "SP", true},
	{"SP-123456/O-3", "CRC", "RJ", false},
	{"invalid", "OAB", "", false},
	{"123456/SP", "CREA", "", false},
	{"", "OAB", "", false},
	{"123456/SP", "oab", "", false}, // the council is matched exactly

	// Cases of the shared contract
	{"123456", "OAB", "", false},
	{"1234567/SP", "OAB", "", false},
	{"123456/ZZ", "OAB", "", false},
	{"123456-RJ", "OAB", "SP", false},
	{"SP/12345", "CRP", "", false},
	{"SP-123456-3", "CRC", "", false},
	{"SP-123456/O", "CRC", "", false},
	{"SP-12345/O-3", "CRC", "", false},
	{"SP-123456/X-3", "CRC", "", false},
	{"SP-123456/T-3", "CRC", "", false},
	{"SP-123456/S-3", "CRC", "", false},
	{"SP-123456/O-3 T-ZZ", "CRC", "", false},
	{"SP-123456/O-3 T", "CRC", "", false},
	{"99/12345", "CRP", "", false},
	{"123456-SP", "OAB", "SP", true},
	{"54321/RJ", "CRM", "", true},
	{"12345/MG", "CRO", "", true},
	{"06/12345", "CRP", "SP", true},
	{"01/12345", "CRP", "", true},
	{"24/12345", "CRP", "", true},
	{"2412345", "CRP", "", true},
	{"DF-000001/P-7", "CRC", "", true},
	{"DF-000002/O-5", "CRC", "", true},
	{"SP-123456/O-3 T-MG", "CRC", "", true},
	{"TO-654321/P-8 T-SC", "CRC", "", true},
	{"PI-111222/O-5 S-AC", "CRC", "", true},
	{"SP-123456/O-3 T-MG", "CRC", "SP", true},
	{"SP-123456/O-3 T-MG", "CRC", "MG", false},
	{"CRO-SP 12345", "CRO", "SP", true},
	{"CRO-SP-TPD 1234", "CRO", "SP", true},
	{"CRO-SP-TSB 1234", "CRO", "SP", true},
	{"CRO-SP-ASB 1234", "CRO", "SP", true},
	{"CRO-SP-APD 1234", "CRO", "SP", true},
	{"CRO-SP-CLM 1234", "CRO", "SP", true},
	{"CRO-SP-CLF 1234", "CRO", "SP", true},
	{"CRO-SP-LPM 1234", "CRO", "SP", true},
	{"CRO-SP-LPF 1234", "CRO", "SP", true},
	{"CRO-SP-PV 1234", "CRO", "SP", true},
	{"CRO-SP-T 1234", "CRO", "SP", true},
	{"CRO-SP 12345-IS", "CRO", "SP", true},
	{"CRO-SP-TSB 1234-IS", "CRO", "SP", true},
	{"CRO-SP 12345-R", "CRO", "SP", true},
	{"CRO-SP-TPD 1234-R", "CRO", "SP", true},
	{"CRO-XX 12345", "CRO", "", false},
	{"CRO-SP-ABC 1234", "CRO", "", false},
	{"CRO-SP-PV 1234-IS", "CRO", "", false},
	{"CRO-SP-TSB 1234-R", "CRO", "", false},
	{"CRO-SP-CLM 1234-R", "CRO", "", false},
	{"CRO 12345", "CRO", "", false},
	{"CRM-SP 12345", "CRO", "", false},
	{"CRO-RJ 12345", "CRO", "SP", false},
	{"CRO-SP-TPD 1234-IS", "CRO", "", true},
	{"CRO-SP 12", "CRO", "", false},
	{"12345/SP", "CRO", "sp", true},
	{"12345/SP", "CRO", " sp ", true},
	{"12@3456/SP", "OAB", "", false},
	{"123456/S@P", "OAB", "", false},
	{"12345/SP😀", "CRM", "", false},
	{"06/12@345", "CRP", "", false},
	{"SP-123456/O-3!", "CRC", "", false},
	{"CRO-SP@ 12345", "CRO", "", false},
	{"123.456-SP", "OAB", "", true},
	{" 123456 / SP ", "OAB", "", true},
	{"123456/sp", "OAB", "sp", true},
	{"06/12345", "CRP", "RJ", true},
	{"CRO-SP-TPD 1234", "CRO", "", true},
	{"123456/SP", "", "", false},
}

func TestIsValid(t *testing.T) {
	for _, table := range tests {
		res := registroprofissional.IsValid(registroprofissional.IsValidParams{
			Value: table.value, Council: table.council, State: table.state,
		})
		if res != table.expected {
			t.Errorf("Failing for %v/%v state=%v \t Expected: %v | Received: %v", table.value, table.council, table.state, table.expected, res)
		}
	}
}
