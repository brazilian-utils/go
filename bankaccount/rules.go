package bankaccount

import "strings"

// accountRule is the rule of a bank that does not use the generic fallback.
// checkDigit is nil when the bank publishes no algorithm: the account is then
// checked by structure only.
type accountRule struct {
	minAgency, maxAgency   int
	minAccount, maxAccount int
	checkDigit             func(agency, account string) int
}

var structureOnly = accountRule{1, 5, 1, 13, nil}

// rules has the banks checked by their own rule. The Verhoeff digit of Nubank
// and the weights of HSBC/Kirton are the ones of brazilian-utils/javascript,
// based on github.com/Xerpa/bran_checker and on the Icatu Seguros compendium
// of check digit rules.
var rules = map[string]accountRule{
	"260": {4, 4, 5, 13, nubankDigit},
	"399": {4, 4, 6, 6, hsbcDigit},

	"102": structureOnly, // XP
	"197": structureOnly, // Stone
	"290": structureOnly, // PagBank
	"323": structureOnly, // Mercado Pago
	"336": structureOnly, // C6
	"380": structureOnly, // PicPay
	"403": structureOnly, // Cora
	"623": structureOnly, // Pan
	"655": structureOnly, // BV
}

// isValid checks an agency, an account and a digit that already have the shape
// IsValid asks for.
func (rule accountRule) isValid(agency, account, digit string) bool {
	if len(agency) < rule.minAgency || len(agency) > rule.maxAgency ||
		len(account) < rule.minAccount || len(account) > rule.maxAccount {
		return false
	}
	if len(digit) != 1 || !digitsRegex.MatchString(digit) {
		return false
	}
	return rule.checkDigit == nil || rule.checkDigit(agency, account) == int(digit[0]-'0')
}

var hsbcWeights = [...]int{8, 9, 2, 3, 4, 5, 6, 7, 8, 9}

func hsbcDigit(agency, account string) int {
	sum := 0
	for i, digit := range agency + account {
		sum += int(digit-'0') * hsbcWeights[i]
	}
	// A remainder of 10 gives 0.
	return sum % 11 % 10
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
func nubankDigit(_, account string) int {
	account = strings.TrimLeft(account[:len(account)-1], "0") + account[len(account)-1:]
	checksum := 0
	for i := range len(account) {
		digit := int(account[len(account)-1-i] - '0')
		checksum = verhoeffMultiplication[checksum][verhoeffPermutation[(i+1)%8][digit]]
	}
	return verhoeffInverse[checksum]
}
