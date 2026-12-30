package cnpj

import (
	"fmt"
	"math/rand"
	"strings"
)

const digitChars = "0123456789"

const alnumChars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

const unassignedBranch = "0000"

// GenerateOptions controls Generate.
type GenerateOptions struct {
	// Version picks the format: 1 (default, numeric) or 2 (alphanumeric).
	Version int
	// Branch is the número de ordem (1-9999), written with digits only in
	// both versions; random when 0 or invalid.
	Branch int
}

// Generate generates a random valid CNPJ string. With no options, a
// numeric (version 1) CNPJ with a random branch is returned. The root and
// a random branch may have letters in version 2.
func Generate(opts ...GenerateOptions) string {
	var o GenerateOptions
	if len(opts) > 0 {
		o = opts[0]
	}

	chars := digitChars
	if o.Version == 2 {
		chars = alnumChars
	}

	branch := fmt.Sprintf("%04d", o.Branch)
	if o.Branch < 1 || o.Branch > 9999 {
		branch = randomChars(chars, 4)
		for branch == unassignedBranch {
			branch = randomChars(chars, 4)
		}
	}

	base := randomChars(chars, 8) + branch
	return base + checkDigits(base)
}

func randomChars(chars string, size int) string {
	var b strings.Builder
	for i := 0; i < size; i++ {
		b.WriteByte(chars[rand.Intn(len(chars))])
	}
	return b.String()
}
