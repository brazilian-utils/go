package voterid

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

// State to federative union code mapping
var stateToFUCode = map[string]string{
	"SP": "01",
	"MG": "02",
	"RJ": "03",
	"RS": "04",
	"BA": "05",
	"PR": "06",
	"CE": "07",
	"PE": "08",
	"SC": "09",
	"GO": "10",
	"MA": "11",
	"PB": "12",
	"PA": "13",
	"ES": "14",
	"PI": "15",
	"RN": "16",
	"AL": "17",
	"MT": "18",
	"MS": "19",
	"DF": "20",
	"SE": "21",
	"AM": "22",
	"RO": "23",
	"AC": "24",
	"AP": "25",
	"RR": "26",
	"TO": "27",
	"ZZ": "28", // For voter IDs issued to foreigners
}

// Generate generates a random valid Brazilian voter ID
// The federativeUnion parameter accepts state abbreviations (e.g., "SP", "MG", "RJ"),
// case-insensitive. The default is "ZZ", for voter IDs issued to foreigners, which is
// also used when the state code is unknown
func Generate(federativeUnion ...string) string {
	state := "ZZ"
	if len(federativeUnion) > 0 {
		state = strings.ToUpper(helpers.TrimSpace(federativeUnion[0]))
	}

	ufCode, exists := stateToFUCode[state]
	if !exists {
		ufCode = stateToFUCode["ZZ"]
	}

	// Generate random 8-digit sequential number
	sequentialNumber := fmt.Sprintf("%08d", rand.Intn(100000000))

	return sequentialNumber + ufCode + checkDigits(sequentialNumber, ufCode)
}
