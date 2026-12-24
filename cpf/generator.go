package cpf

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

// Generate generates a random valid CPF string. A state code such as "SP"
// (case-insensitive) sets the 9th digit to the fiscal region of that state;
// without one, or with an unknown one, the digit is random.
func Generate(state ...string) string {
	region := ""
	if len(state) > 0 {
		region = fiscalRegion(state[0])
	}

	for {
		base := fmt.Sprintf("%08d", rand.Intn(100000000))
		if region == "" {
			base += strconv.Itoa(rand.Intn(10))
		} else {
			base += region
		}
		if !helpers.IsRepeated(base) {
			return base + checkDigits(base)
		}
	}
}

// fiscalRegion returns the 9th digit of a CPF issued in a state, or an empty
// string for an unknown state.
func fiscalRegion(state string) string {
	code := strings.ToUpper(helpers.TrimSpace(state))
	for region, states := range statesByFiscalRegion {
		if helpers.Contains(states, code) {
			return string(region)
		}
	}
	return ""
}
