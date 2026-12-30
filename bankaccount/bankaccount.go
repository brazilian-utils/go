// Package bankaccount validates a Brazilian bank account (bank code,
// agency, account and check digit).
//
// Banco do Brasil, Santander, Banrisul, Caixa, Bradesco, Nubank, Itaú,
// HSBC/Kirton and Citibank are checked by their own check digit algorithm, and
// 18 other banks, which publish none, by structure only (see rules.go). Every
// other bank uses a generic fallback (mod 10 / mod 11 over the account number).
package bankaccount

import (
	"strconv"
	"strings"

	"github.com/brazilian-utils/go/bank"
	"github.com/brazilian-utils/go/helpers"
)

// IsValidParams carries the fields of a bank account. Mask characters are
// ignored in every field.
type IsValidParams struct {
	// BankCode is the 3-digit COMPE code.
	BankCode string
	// Agency is 1 to 5 digits, without its check digit.
	Agency string
	// Account is 1 to 13 digits, without its check digit.
	Account string
	// Digit is the check digit of the account: 1 or 2 characters, where "X"
	// (Banco do Brasil) and "P" (Bradesco) stand for 10.
	Digit string
}

// IsValid validates a Brazilian bank account. BankCode must be the code of a
// bank in package bank. The size of the agency and of the account and the check
// digit follow the rule of the bank; a bank without its own rule uses the
// generic fallback (the digit must match mod 10 or mod 11 over the account; a
// 2-digit one chains mod 10 then mod 11).
func IsValid(params IsValidParams) bool {
	bankCode := helpers.OnlyNumbers(params.BankCode)
	agency := helpers.OnlyNumbers(params.Agency)
	account := helpers.OnlyNumbers(params.Account)
	digit := onlyCheckDigit(params.Digit)

	if !bank.IsValidCode(bankCode) ||
		agency == "" || len(agency) > 5 ||
		account == "" || len(account) > 13 {
		return false
	}
	if rule, exists := rules[bankCode]; exists {
		return rule.isValid(agency, account, digit)
	}
	return isValidGeneric(account, digit)
}

// onlyCheckDigit keeps only the characters a check digit may have.
func onlyCheckDigit(value string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r == 'P' || r == 'X' {
			return r
		}
		return -1
	}, strings.ToUpper(value))
}

func isValidGeneric(account, digit string) bool {
	first := strconv.Itoa(mod10(account))
	if len(digit) == 2 {
		return digit == first+strconv.Itoa(mod11(account+first, 9)%10)
	}
	mod := mod11(account, 9)
	return digit == first || digit == strconv.Itoa(mod) ||
		// Some banks write 1 for a remainder of 0 or 1.
		digit == "1" && (mod == 0 || mod == 10)
}

// mod10 computes a modulus 10 check digit (weights 2 and 1 from the right).
func mod10(digits string) int {
	sum := 0
	for i := 0; i < len(digits); i++ {
		value := int(digits[len(digits)-1-i] - '0')
		if i%2 == 0 {
			value *= 2
		}
		if value > 9 {
			value -= 9
		}
		sum += value
	}
	return (10 - sum%10) % 10
}

// mod11 computes a modulus 11 check digit, from 0 to 10, with the weights 2 to
// maxWeight cycling from the right.
func mod11(digits string, maxWeight int) int {
	sum := 0
	weight := 2
	for i := len(digits) - 1; i >= 0; i-- {
		sum += int(digits[i]-'0') * weight
		weight++
		if weight > maxWeight {
			weight = 2
		}
	}
	return (11 - sum%11) % 11
}
