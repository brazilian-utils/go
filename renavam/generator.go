package renavam

import (
	"fmt"
	"math/rand"
	"strconv"

	"github.com/brazilian-utils/go/helpers"
)

// Generate generates a random valid RENAVAM (11 digits, unformatted).
func Generate() string {
	for {
		base := fmt.Sprintf("%010d", rand.Int63n(10000000000))
		if !helpers.IsRepeated(base) {
			return base + strconv.Itoa(checkDigit(base))
		}
	}
}
