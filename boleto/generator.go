package boleto

import (
	"fmt"
	"math/rand"
	"strings"
)

// GenerateOptions controls Generate.
type GenerateOptions struct {
	// Type picks the layout: "arrecadacao" gives a 48-digit boleto de
	// arrecadação, anything else (default) a 47-digit cobrança bancária.
	Type string
}

// Generate generates a random valid boleto linha digitável. By default a
// 47-digit cobrança bancária; Type "arrecadacao" generates a 48-digit boleto de
// arrecadação instead.
func Generate(opts ...GenerateOptions) string {
	if len(opts) > 0 && opts[0].Type == "arrecadacao" {
		return generateArrecadacao()
	}
	return generateCobranca()
}

func randDigits(n int) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		b.WriteByte(byte('0' + rand.Intn(10)))
	}
	return b.String()
}

// generateCobranca builds a cobrança bancária in reais, with or without a due
// date (factor 0000, or 1000 to 9999).
func generateCobranca() string {
	field1 := randDigits(3) + string(realCurrencyCode) + randDigits(5)
	field2 := randDigits(10)
	field3 := randDigits(10)

	factor := rand.Intn(9001) + 999
	if factor == 999 {
		factor = 0
	}
	tail := fmt.Sprintf("%04d%s", factor, randDigits(10))

	general := getMod11(field1[:4] + tail + field1[4:] + field2 + field3)
	return fmt.Sprintf("%s%c%s%c%s%c%c%s",
		field1, getMod10(field1), field2, getMod10(field2), field3, getMod10(field3), general, tail)
}

// generateArrecadacao builds a boleto de arrecadação of a random segment (1 to
// 7) and value identifier (6 to 9).
func generateArrecadacao() string {
	head := fmt.Sprintf("%s%d%d", arrecadacaoProduct, rand.Intn(7)+1, rand.Intn(4)+6)
	checkDigit := arrecadacaoCheckDigit(head[2])
	body := randDigits(40)
	barcode := head + string(checkDigit(head+body)) + body

	var b strings.Builder
	for start := 0; start < len(barcode); start += arrecadacaoBlockLength {
		block := barcode[start : start+arrecadacaoBlockLength]
		b.WriteString(block)
		b.WriteByte(checkDigit(block))
	}
	return b.String()
}
