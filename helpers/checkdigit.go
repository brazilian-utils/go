package helpers

// GS1CheckDigit computes the GS1 check digit (modulus 10, weights 3 and 1
// from the right) used by GTIN and ISBN-13. digits must have only digits.
func GS1CheckDigit(digits string) int {
	sum := 0
	for i := 0; i < len(digits); i++ {
		weight := 3
		if i%2 == 1 {
			weight = 1
		}
		sum += weight * int(digits[len(digits)-1-i]-'0')
	}
	return (10 - sum%10) % 10
}

// Mod11CheckDigit computes a modulus 11 check digit with the weights 2 to
// 9 cycling from the right, where 10 and 11 become 0. digits may have the
// upper case letters of an alphanumeric CNPJ, valued by their ASCII code
// minus 48.
func Mod11CheckDigit(digits string) int {
	sum := 0
	weight := 2
	for i := len(digits) - 1; i >= 0; i-- {
		sum += int(digits[i]-'0') * weight
		weight++
		if weight > 9 {
			weight = 2
		}
	}
	if rest := sum % 11; rest > 1 {
		return 11 - rest
	}
	return 0
}
