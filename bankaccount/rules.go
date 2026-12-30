package bankaccount

import (
	"strconv"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

// accountRule is the rule of a bank that does not use the generic fallback.
// checkDigit gives every check digit that is right for the account, usually
// one. It is nil when the bank publishes no algorithm: the account is then
// checked by structure only.
type accountRule struct {
	minAgency, maxAgency   int
	minAccount, maxAccount int
	checkDigit             func(agency, account string) string
}

var structureOnly = accountRule{1, 5, 1, 13, nil}

// rules has the banks checked by their own rule. They are the ones of
// brazilian-utils/javascript, based on github.com/Xerpa/bran_checker and on
// the Icatu Seguros compendium of check digit rules.
var rules = map[string]accountRule{
	"001": {4, 5, 8, 10, bancoDoBrasilDigit},
	"033": {4, 4, 8, 8, santanderDigit},
	"041": {4, 4, 9, 9, banrisulDigit},
	"104": {4, 4, 11, 12, caixaDigits},
	"237": {4, 4, 7, 7, bradescoDigit},
	"260": {4, 4, 5, 13, nubankDigit},
	"341": {4, 4, 5, 5, itauDigit},
	"399": {4, 4, 6, 6, hsbcDigit},
	"745": {4, 4, 10, 10, citibankDigit},

	"077": structureOnly, // Inter
	"085": structureOnly, // Ailos
	"102": structureOnly, // XP
	"136": structureOnly, // Unicred
	"197": structureOnly, // Stone
	"208": structureOnly, // BTG Pactual
	"212": structureOnly, // Original
	"290": structureOnly, // PagBank
	"318": structureOnly, // BMG
	"323": structureOnly, // Mercado Pago
	"336": structureOnly, // C6
	"380": structureOnly, // PicPay
	"403": structureOnly, // Cora
	"623": structureOnly, // Pan
	"655": structureOnly, // BV
	"707": structureOnly, // Daycoval
	"748": structureOnly, // Sicredi
	"756": structureOnly, // Sicoob
}

// isValid checks an agency, an account and a digit that already have the shape
// IsValid asks for.
func (rule accountRule) isValid(agency, account, digit string) bool {
	if len(agency) < rule.minAgency || len(agency) > rule.maxAgency ||
		len(account) < rule.minAccount || len(account) > rule.maxAccount ||
		len(digit) != 1 {
		return false
	}
	if rule.checkDigit == nil {
		return helpers.IsDigits(digit)
	}
	return strings.Contains(rule.checkDigit(agency, account), digit)
}

// weightedSum multiplies each digit by the weight in the same position.
func weightedSum(digits string, weights ...int) int {
	sum := 0
	for i, weight := range weights {
		sum += int(digits[i]-'0') * weight
	}
	return sum
}

func bancoDoBrasilDigit(_, account string) string {
	digit := mod11(account, 9)
	if digit == 10 {
		return "X"
	}
	return strconv.Itoa(digit)
}

func santanderDigit(agency, account string) string {
	// Only the units of each product matter, and so of their sum.
	sum := weightedSum(agency+account, 9, 7, 3, 1, 9, 7, 1, 3, 1, 9, 7, 3)
	return strconv.Itoa((10 - sum%10) % 10)
}

func banrisulDigit(_, account string) string {
	switch rest := weightedSum(account, 3, 2, 4, 7, 6, 5, 4, 3, 2) % 11; rest {
	case 0:
		return "0"
	case 1:
		return "6"
	default:
		return strconv.Itoa(11 - rest)
	}
}

// caixaDigits uses the agency and the account; an account of 12 digits is also
// accepted with the digit of the account alone.
func caixaDigits(agency, account string) string {
	digits := strconv.Itoa(mod11(agency+account, 9) % 10)
	if len(account) == 12 {
		digits += strconv.Itoa(mod11(account, 9) % 10)
	}
	return digits
}

func bradescoDigit(_, account string) string {
	digit := mod11(account, 7)
	if digit == 10 {
		return "P"
	}
	return strconv.Itoa(digit)
}

func itauDigit(agency, account string) string {
	return strconv.Itoa(mod10(agency + account))
}

func hsbcDigit(agency, account string) string {
	// A remainder of 10 gives 0.
	return strconv.Itoa(weightedSum(agency+account, 8, 9, 2, 3, 4, 5, 6, 7, 8, 9) % 11 % 10)
}

func citibankDigit(_, account string) string {
	rest := weightedSum(account, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2) % 11
	if rest <= 1 {
		return "0"
	}
	return strconv.Itoa(11 - rest)
}

var verhoeffMultiplication = [10][10]int{
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
	{1, 2, 3, 4, 0, 6, 7, 8, 9, 5},
	{2, 3, 4, 0, 1, 7, 8, 9, 5, 6},
	{3, 4, 0, 1, 2, 8, 9, 5, 6, 7},
	{4, 0, 1, 2, 3, 9, 5, 6, 7, 8},
	{5, 9, 8, 7, 6, 0, 4, 3, 2, 1},
	{6, 5, 9, 8, 7, 1, 0, 4, 3, 2},
	{7, 6, 5, 9, 8, 2, 1, 0, 4, 3},
	{8, 7, 6, 5, 9, 3, 2, 1, 0, 4},
	{9, 8, 7, 6, 5, 4, 3, 2, 1, 0},
}

var verhoeffPermutation = [8][10]int{
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
	{1, 5, 7, 6, 2, 8, 3, 0, 9, 4},
	{5, 8, 0, 3, 7, 9, 6, 1, 4, 2},
	{8, 9, 1, 6, 0, 4, 3, 5, 2, 7},
	{9, 4, 5, 3, 1, 2, 6, 8, 7, 0},
	{4, 2, 8, 6, 5, 7, 3, 9, 0, 1},
	{2, 7, 9, 3, 8, 0, 6, 4, 1, 5},
	{7, 0, 4, 6, 9, 1, 3, 2, 5, 8},
}

var verhoeffInverse = [10]int{0, 4, 3, 2, 1, 5, 6, 7, 8, 9}

// nubankDigit is the Verhoeff digit of the account without leading zeros.
func nubankDigit(_, account string) string {
	account = strings.TrimLeft(account[:len(account)-1], "0") + account[len(account)-1:]
	checksum := 0
	for i := range len(account) {
		digit := int(account[len(account)-1-i] - '0')
		checksum = verhoeffMultiplication[checksum][verhoeffPermutation[(i+1)%8][digit]]
	}
	return strconv.Itoa(verhoeffInverse[checksum])
}
