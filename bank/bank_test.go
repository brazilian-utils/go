package bank_test

import (
	"testing"

	"github.com/brazilian-utils/go/bank"
)

func TestGetByCode(t *testing.T) {
	bb := bank.GetByCode("001")
	if bb == nil || bb.ISPB != "00000000" || bb.Name != "Banco do Brasil S.A." {
		t.Errorf("Unexpected result for code 001: %+v", bb)
	}

	unpadded := bank.GetByCode("1")
	if unpadded == nil || unpadded.Code != "001" {
		t.Errorf("Unexpected result for unpadded code 1: %+v", unpadded)
	}

	num := bank.GetByCode(1)
	if num == nil || num.Code != "001" {
		t.Errorf("Unexpected result for numeric code 1: %+v", num)
	}

	itau := bank.GetByCode("341")
	if itau == nil || itau.ISPB != "60701190" || itau.Name != "ITAÚ UNIBANCO S.A." {
		t.Errorf("Unexpected result for code 341: %+v", itau)
	}

	if bank.GetByCode("999") != nil {
		t.Error("Expected nil for nonexistent code 999")
	}
	if bank.GetByCode("abc") != nil {
		t.Error("Expected nil for abc")
	}
	if bank.GetByCode("") != nil {
		t.Error("Expected nil for empty code")
	}
}

func TestGetByIspb(t *testing.T) {
	bb := bank.GetByIspb("00000000")
	if bb == nil || bb.Code != "001" {
		t.Errorf("Unexpected result for ISPB 00000000: %+v", bb)
	}

	itau := bank.GetByIspb("60701190")
	if itau == nil || itau.Code != "341" {
		t.Errorf("Unexpected result for ISPB 60701190: %+v", itau)
	}

	if bank.GetByIspb("99999999") != nil {
		t.Error("Expected nil for nonexistent ISPB")
	}
	if bank.GetByIspb("abc") != nil {
		t.Error("Expected nil for abc")
	}
	if bank.GetByIspb("") != nil {
		t.Error("Expected nil for empty value")
	}
}

func TestList(t *testing.T) {
	all := bank.List()
	// The Banco Central updates the list daily, so the total is not fixed.
	if len(all) < 400 {
		t.Errorf("Expected at least 400 banks, got %d", len(all))
	}
}

func TestGetByCodeOutsideCompe(t *testing.T) {
	b := bank.GetByCode("516")
	if b == nil || b.ISPB != "36583700" {
		t.Errorf("Unexpected result for 516: %+v", b)
	}
	b = bank.GetByIspb("56198117")
	if b == nil || b.Code != "692" {
		t.Errorf("Unexpected result for 56198117: %+v", b)
	}
}

func TestGetByCodeInputs(t *testing.T) {
	tests := []struct {
		input    interface{}
		expected string
	}{
		{"0-01", "001"},
		{" 341/", "341"},
		{"0x1", "001"},
		{341.0, "341"},
		{uint8(1), "001"},
		{"00001", ""},
		{"0341", ""},
		{1.5, ""},
		{-1, ""},
		{"---", ""},
		{nil, ""},
	}
	for _, table := range tests {
		code := ""
		if b := bank.GetByCode(table.input); b != nil {
			code = b.Code
		}
		if code != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, code)
		}
	}
}

func TestGetByIspbInputs(t *testing.T) {
	tests := []struct {
		input    interface{}
		expected string
	}{
		{"00.000.000", "001"},
		{"0", "001"},
		{0, "001"},
		{" 60.701.190 ", "341"},
		{60701190, "341"},
		{"0000000000", ""},
		{"060701190", ""},
		{"60701190A", ""},
		{-1, ""},
		{"", ""},
		{nil, ""},
	}
	for _, table := range tests {
		code := ""
		if b := bank.GetByIspb(table.input); b != nil {
			code = b.Code
		}
		if code != table.expected {
			t.Errorf("Failing for %v \t Expected: %v | Received: %v", table.input, table.expected, code)
		}
	}
}
