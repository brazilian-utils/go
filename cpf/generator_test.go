package cpf_test

import (
	"testing"

	"github.com/brazilian-utils/go/cpf"
)

func TestGenerate(t *testing.T) {
	generated := cpf.Generate()
	if len(generated) != 11 {
		t.Errorf("Expected generated CPF to have 11 characters, got %d", len(generated))
	}
	if !cpf.IsValid(generated) {
		t.Errorf("Expected generated CPF to be valid, got %v", generated)
	}
}

func TestGenerateMultiple(t *testing.T) {
	for i := 0; i < 100; i++ {
		generated := cpf.Generate()
		if !cpf.IsValid(generated) {
			t.Fatalf("Generated invalid CPF on iteration %d: %v", i, generated)
		}
	}
}

func TestGenerateWithState(t *testing.T) {
	tests := []struct {
		state  string
		region byte
	}{
		{"SP", '8'},
		{"RS", '0'},
		{" pr ", '9'},
	}
	for _, table := range tests {
		for i := 0; i < 20; i++ {
			generated := cpf.Generate(table.state)
			if !cpf.IsValid(generated) || generated[8] != table.region {
				t.Fatalf("Unexpected CPF for state %q: %v", table.state, generated)
			}
		}
	}
	if generated := cpf.Generate("XX"); !cpf.IsValid(generated) {
		t.Errorf("Expected a valid CPF for an unknown state, got %v", generated)
	}
}
