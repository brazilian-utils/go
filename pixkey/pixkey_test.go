package pixkey_test

import (
	"testing"

	"github.com/brazilian-utils/go/pixkey"
)

func TestGetInfo(t *testing.T) {
	tests := []struct {
		input        string
		expectedType string
		expectedVal  string
	}{
		{"123.456.789-09", "cpf", "12345678909"},
		{"00.038.166/0001-05", "cnpj", "00038166000105"},
		{"fulano_da_silva.recebedor@example.com", "email", "fulano_da_silva.recebedor@example.com"},
		{"+5561912345678", "phone", "+5561912345678"},
		{"71c7d9be-4b85-4e43-9f1c-1f3b8b4e9a2d", "evp", "71c7d9be-4b85-4e43-9f1c-1f3b8b4e9a2d"},
		{" 71C7D9BE-4B85-4E43-9F1C-1F3B8B4E9A2D ", "evp", "71c7d9be-4b85-4e43-9f1c-1f3b8b4e9a2d"},
		{"Fulano@Example", "email", "fulano@example"},
		{"12.abc.345/01de-35", "cnpj", "12ABC34501DE35"},
		{"(11) 98765-4321", "phone", "+5511987654321"},
		{"11987654321", "phone", "+5511987654321"},
		{"5511987654321", "phone", "+5511987654321"},
		{"0055 11 98765-4321", "phone", "+5511987654321"},
		{"55 98765-4321", "phone", "+5555987654321"},
	}
	for _, table := range tests {
		info := pixkey.GetInfo(table.input)
		if info == nil {
			t.Errorf("Failing for %v \t Expected non-nil info", table.input)
			continue
		}
		if info.Type != table.expectedType || info.Value != table.expectedVal {
			t.Errorf("Failing for %v \t Expected: %v/%v | Received: %v/%v", table.input, table.expectedType, table.expectedVal, info.Type, info.Value)
		}
	}

	if pixkey.GetInfo("11257245286") != nil {
		t.Error("Expected nil for invalid CPF")
	}
	if pixkey.GetInfo("") != nil {
		t.Error("Expected nil for empty input")
	}
}

var isValidTests = []struct {
	input    string
	expected bool
}{
	{"123.456.789-09", true},
	{"00.038.166/0001-05", true},
	{"fulano_da_silva.recebedor@example.com", true},
	{"+5561912345678", true},
	{"71c7d9be-4b85-4e43-9f1c-1f3b8b4e9a2d", true},
	{"11257245286", false},
	{"fulano@example", true},
	{"1130000000", false},
	{"", false},
	{"a@localhost", true},
	{"a&b@example.com", false},
	{"\"fulano\"@example.com", false},
	{"fulano@example.com.", false},
	{"fulano@exa_mple.com", false},
	{"a@bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb.com", false},
	{"12ABC34501DE35", true},
	{"12ABC34501DE36", false},
	{"00000000000000", false},
	{"11111111111", false},
	{"abc123.456.789-09", false},
	{"1234/56789/09", false},
	{"1.2.3.4.5.6.7.8.9.0.9", false},
	{"tel: (11) 98765-4321", false},
	{"+55 (20) 98765-4321", false}, // DDD not in use
	{"+55 (11) 68765-4321", false},
	{"+55 (11) 3000-0000", false},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := pixkey.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

func TestIsValidTypes(t *testing.T) {
	tests := []struct {
		types    []string
		expected bool
	}{
		{nil, true},
		{[]string{}, false},
		{[]string{"cpf"}, true},
		{[]string{"email", "phone"}, false},
	}
	for _, table := range tests {
		if res := pixkey.IsValid("123.456.789-09", pixkey.IsValidOptions{Types: table.types}); res != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.types, table.expected, res)
		}
	}
}
