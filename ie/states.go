package ie

import (
	"strconv"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

// alCompanyTypes are the values of the third digit of an AL registration:
// 0 normal, 3 produtor rural, 5 substituta, 7 micro-empresa ambulante and
// 8 micro-empresa.
const alCompanyTypes = "03578"

// goPrefixes is the union of the official sources, which disagree: the norm
// (IN 946/09-GSF) gives 10, 11 and 20, the SINTEGRA page adds 21 to 29 and the
// roteiro de crítica of the Secretaria da Economia adds 15.
var goPrefixes = []string{"10", "11", "15", "20", "21", "22", "23", "24", "25", "26", "27", "28", "29"}

// goDualDigitIE is the GO registration that accepts both 0 and 1 as its check
// digit.
const goDualDigitIE = "11094402"

// Weights of the old 14-digit PE registration and of the 2 check digits of SP.
var (
	peLegacyWeights = []int{5, 4, 3, 2, 1, 9, 8, 7, 6, 5, 4, 3, 2}
	spFirstWeights  = []int{1, 3, 4, 5, 6, 7, 8, 10}
	spSecondWeights = []int{3, 2, 10, 9, 8, 7, 6, 5, 4, 3, 2}
)

// descendingSum adds the digits multiplied by a weight that starts at start
// and goes down by 1, back to wrap after 2.
func descendingSum(digits string, start, wrap int) int {
	sum := 0
	weight := start
	for i := 0; i < len(digits); i++ {
		sum += digitAt(digits, i) * weight
		weight--
		if weight == 1 {
			weight = wrap
		}
	}
	return sum
}

// weightedSum adds the digits multiplied by the weight of each position.
func weightedSum(digits string, weights []int) int {
	sum := 0
	for i := range digits {
		sum += digitAt(digits, i) * weights[i]
	}
	return sum
}

// complement is the check digit modulus - (sum mod modulus), where 10 and 11
// become 0.
func complement(sum, modulus int) int {
	if digit := modulus - sum%modulus; digit < 10 {
		return digit
	}
	return 0
}

// digitAt returns the digit of a position.
func digitAt(ie string, position int) int {
	return int(ie[position] - '0')
}

func hasPrefix(ie string, prefixes ...string) bool {
	return len(ie) >= 2 && helpers.Contains(prefixes, ie[:2])
}

// isValidMod11 is the rule most states share: 8 digits, weights 9 to 2, and a
// modulus 11 check digit.
func isValidMod11(ie string) bool {
	return len(ie) == 9 && digitAt(ie, 8) == complement(descendingSum(ie[:8], 9, 9), 11)
}

// hasCheckDigitsACDF is the rule AC and DF share: 11 digits and 2 modulus 11
// check digits.
func hasCheckDigitsACDF(ie string) bool {
	if len(ie) != 13 {
		return false
	}
	return digitAt(ie, 11) == complement(descendingSum(ie[:11], 4, 9), 11) &&
		digitAt(ie, 12) == complement(descendingSum(ie[:12], 5, 9), 11)
}

func isValidAC(ie string) bool {
	return hasPrefix(ie, "01") && hasCheckDigitsACDF(ie)
}

func isValidAL(ie string) bool {
	return hasPrefix(ie, "24") && isValidMod11(ie) && strings.Contains(alCompanyTypes, ie[2:3])
}

// isValidAP adds a constant to the sum of some ranges of registrations, which
// also changes the check digit that replaces 11.
func isValidAP(ie string) bool {
	if len(ie) != 9 || !hasPrefix(ie, "03") {
		return false
	}

	extra, digitFor11 := 0, 0
	switch body := ie[:8]; {
	case body >= "03000001" && body <= "03017000":
		extra = 5
	case body >= "03017001" && body <= "03019022":
		extra, digitFor11 = 9, 1
	}

	digit := 11 - (extra+descendingSum(ie[:8], 9, 9))%11
	switch digit {
	case 10:
		digit = 0
	case 11:
		digit = digitFor11
	}
	return digitAt(ie, 8) == digit
}

// isValidBA computes the last check digit first. The modulus depends on the
// first digit of the 8-digit form, the second one of the 9-digit form.
func isValidBA(ie string) bool {
	if len(ie) != 8 && len(ie) != 9 {
		return false
	}

	modulus := 10
	if strings.Contains("679", ie[len(ie)-8:len(ie)-7]) {
		modulus = 11
	}

	size := len(ie) - 2
	body := ie[:size]
	last := complement(descendingSum(body, size+1, 0), modulus)
	first := complement(descendingSum(body+strconv.Itoa(last), size+2, 0), modulus)
	return digitAt(ie, size) == first && digitAt(ie, size+1) == last
}

// isValidDF accepts 08 besides 07, since the numbers starting with 07 ran out.
func isValidDF(ie string) bool {
	return hasPrefix(ie, "07", "08") && hasCheckDigitsACDF(ie)
}

// isValidGO follows the roteiro de crítica of the Secretaria da Economia: in a
// range of registrations the check digit 10 becomes 1 instead of 0.
func isValidGO(ie string) bool {
	if len(ie) != 9 || !hasPrefix(ie, goPrefixes...) {
		return false
	}

	body, digit := ie[:8], digitAt(ie, 8)
	if body == goDualDigitIE {
		return digit == 0 || digit == 1
	}
	sum := descendingSum(body, 9, 9)
	if sum%11 == 1 && body >= "10103105" && body <= "10119997" {
		return digit == 1
	}
	return digit == complement(sum, 11)
}

func isValidMA(ie string) bool {
	return hasPrefix(ie, "12") && isValidMod11(ie)
}

// isValidMG computes the first check digit with a modulus 10 over the digits
// with a 0 inserted after the municipality (first 3 digits), and the second
// one with a modulus 11.
func isValidMG(ie string) bool {
	if len(ie) != 13 {
		return false
	}

	sum := 0
	for i, r := range ie[:3] + "0" + ie[3:11] {
		product := int(r-'0') * (i%2 + 1)
		sum += product/10 + product%10
	}
	return digitAt(ie, 11) == (10-sum%10)%10 &&
		digitAt(ie, 12) == complement(descendingSum(ie[:12], 3, 11), 11)
}

func isValidMS(ie string) bool {
	return hasPrefix(ie, "28", "50") && isValidMod11(ie)
}

// isValidMT reads the 9-digit form as the 11-digit one without its 2 leading
// zeros.
func isValidMT(ie string) bool {
	if len(ie) != 9 && len(ie) != 11 {
		return false
	}
	ie = helpers.PadLeft(ie, 11)
	return digitAt(ie, 10) == complement(descendingSum(ie[:10], 3, 9), 11)
}

func isValidPA(ie string) bool {
	return hasPrefix(ie, "15", "75", "76", "77", "78", "79") && isValidMod11(ie)
}

// isValidPE accepts the 9-digit eFisco number and the old 14-digit CACEPE one.
func isValidPE(ie string) bool {
	switch len(ie) {
	case 9:
		return digitAt(ie, 7) == complement(descendingSum(ie[:7], 8, 9), 11) &&
			digitAt(ie, 8) == complement(descendingSum(ie[:8], 9, 9), 11)
	case 14:
		return digitAt(ie, 13) == (11-weightedSum(ie[:13], peLegacyWeights)%11)%10
	}
	return false
}

func isValidPR(ie string) bool {
	return len(ie) == 10 &&
		digitAt(ie, 8) == complement(descendingSum(ie[:8], 3, 7), 11) &&
		digitAt(ie, 9) == complement(descendingSum(ie[:9], 4, 7), 11)
}

func isValidRJ(ie string) bool {
	return len(ie) == 8 && digitAt(ie, 7) == complement(descendingSum(ie[:7], 2, 7), 11)
}

func isValidRN(ie string) bool {
	if (len(ie) != 9 && len(ie) != 10) || !hasPrefix(ie, "20") {
		return false
	}
	last := len(ie) - 1
	return digitAt(ie, last) == complement(descendingSum(ie[:last], len(ie), 0), 11)
}

func isValidRO(ie string) bool {
	return len(ie) == 14 && digitAt(ie, 13) == (11-descendingSum(ie[:13], 6, 9)%11)%10
}

// isValidRR has weights 1 to 8 and modulus 9.
func isValidRR(ie string) bool {
	if len(ie) != 9 || !hasPrefix(ie, "24") {
		return false
	}
	return digitAt(ie, 8) == weightedSum(ie[:8], []int{1, 2, 3, 4, 5, 6, 7, 8})%9
}

func isValidRS(ie string) bool {
	return len(ie) == 10 && digitAt(ie, 9) == complement(descendingSum(ie[:9], 2, 9), 11)
}

// isValidSP accepts the 12-digit registration, with check digits in the
// positions 9 and 12, and the produtor rural one: "P" and 12 digits, the
// first one 0, with a check digit in the position 9 only.
func isValidSP(ie string) bool {
	digits, rural := strings.CutPrefix(ie, "P")
	if len(digits) != 12 || !helpers.IsDigits(digits) || (rural && digits[0] != '0') {
		return false
	}
	return digitAt(digits, 8) == weightedSum(digits[:8], spFirstWeights)%11%10 &&
		(rural || digitAt(digits, 11) == weightedSum(digits[:11], spSecondWeights)%11%10)
}

// isValidTO accepts the 9-digit form and the old 11-digit one, whose company
// type (third and fourth digits) is left out of the sum.
func isValidTO(ie string) bool {
	if len(ie) == 11 && helpers.Contains([]string{"01", "02", "03", "99"}, ie[2:4]) {
		ie = ie[:2] + ie[4:]
	}
	return isValidMod11(ie)
}
