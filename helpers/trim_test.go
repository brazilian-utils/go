package helpers_test

import (
	"testing"

	"github.com/brazilian-utils/go/helpers"
)

func TestTrimSpace(t *testing.T) {
	tests := []struct{ input, expected string }{
		{" \t\r\n\v\f a b \u00a0\u2028\u3000", "a b"},
		{"\ufeffa\ufeff", "a"},
		{"\u0085a\u0085", "\u0085a\u0085"},
		{" ", ""},
	}
	for _, table := range tests {
		if res := helpers.TrimSpace(table.input); res != table.expected {
			t.Errorf("Failing for %q \t Expected: %q | Received: %q", table.input, table.expected, res)
		}
	}
}
