package cid10_test

import (
	"reflect"
	"testing"

	"github.com/brazilian-utils/go/cid10"
)

var formatTests = []struct {
	input    string
	expected string
}{
	{"f322", "F32.2"},
	{"A000", "A00.0"},
	{"M545", "M54.5"},
	{"A00.0", "A00.0"},
	{"A00", "A00"},
	{"A00.", "A00"},
	{"A", "A"},
	{"A0", "A0"},
	{" A-00/0 ", "A00.0"},
	{"A00.01", "A00.0"},
	{"A00012345", "A00.0"},
	{"Z999", "Z99.9"},
	{"0A9Z", "0A9.Z"},
	{"", ""},
	{" . ", ""},
}

func TestFormat(t *testing.T) {
	for _, table := range formatTests {
		if res := cid10.Format(table.input); res != table.expected {
			t.Errorf("Failing for %q \t Expected: %q | Received: %q", table.input, table.expected, res)
		}
	}
}

var parseTests = []struct {
	input    string
	expected string
}{
	{"A00.0", "A000"},
	{"A000", "A000"},
	{"A00", "A00"},
	{"f32.2", "F322"},
	{" A-0/0.0 ", "A000"},
	{"A", "A"},
	{"A00.", "A00"},
	{"A00.01", "A000"},
	{"A00012345", "A000"},
	{"0A.9Z", "0A9Z"},
	{"", ""},
	{" . ", ""},
}

func TestParse(t *testing.T) {
	for _, table := range parseTests {
		if res := cid10.Parse(table.input); res != table.expected {
			t.Errorf("Failing for %q \t Expected: %q | Received: %q", table.input, table.expected, res)
		}
	}
}

var isValidTests = []struct {
	input    string
	expected bool
}{
	{"I10.0", false},
	{"A00.0", true},
	{"A00.9", true},
	{"A000", true},
	{"F322", true},
	{"A00", true},
	{"I10", true},
	{"Z99.9", true},
	{"m54.5", true},
	{" M545 ", true},
	{"A00.2", false},
	{"A00.5", false},
	{"I109", false},
	{"U07", true},
	{"U07.1", true},
	{"u072", true},
	{"U07.3", false},
	{"A10", false},
	{"U09.9", false},
	{"", false},
	{"   ", false},
	{"A0", false},
	{"A00-0", false},
	{"A00.00", false},
	{"A00.0 Cólera", false},
	{"constructor", false},
}

func TestIsValid(t *testing.T) {
	for _, table := range isValidTests {
		if res := cid10.IsValid(table.input); res != table.expected {
			t.Errorf("Failing for %q \t Expected: %v | Received: %v", table.input, table.expected, res)
		}
	}
}

var getTests = []struct {
	input    string
	expected *cid10.Cid10
}{
	{"A00.0", &cid10.Cid10{Code: "A000", Description: "Cólera devida a Vibrio cholerae 01, biótipo cholerae"}},
	{"a000", &cid10.Cid10{Code: "A000", Description: "Cólera devida a Vibrio cholerae 01, biótipo cholerae"}},
	{"A00.5", nil},
	{"F322", &cid10.Cid10{Code: "F322", Description: "Episódio depressivo grave sem sintomas psicóticos"}},
	{"A00", &cid10.Cid10{Code: "A00", Description: "Cólera"}},
	{"F32", &cid10.Cid10{Code: "F32", Description: "Episódios depressivos"}},
	{"I10", &cid10.Cid10{Code: "I10", Description: "Hipertensão essencial (primária)"}},
	{"Z99.9", &cid10.Cid10{Code: "Z999", Description: "Dependência de máquina e aparelho capacitante não especificado"}},
	{"F43.0", &cid10.Cid10{Code: "F430", Description: "Reação aguda ao \"stress\""}},
	{"Z76.5", &cid10.Cid10{Code: "Z765", Description: "Pessoa fingindo ser doente [simulação consciente]"}},
	{" m54.5 ", &cid10.Cid10{Code: "M545", Description: "Dor lombar baixa"}},
	{"I10.0", nil},
	{"U07", &cid10.Cid10{Code: "U07", Description: "Uso emergencial do U07"}},
	{"U07.0", &cid10.Cid10{Code: "U070", Description: "Doença por cigarro eletrônico"}},
	{"U07.1", &cid10.Cid10{Code: "U071", Description: "Infecção pelo novo Coronavírus (COVID-19)"}},
	{"U07.2", &cid10.Cid10{Code: "U072", Description: "COVID-19, vírus não identificado"}},
	{"A10", nil},
	{"U09.9", nil},
	{"U10.9", nil},
	{"", nil},
	{"   ", nil},
	{"A00-0", nil},
	{"A00.00", nil},
	{"A00.0 Cólera", nil},
	{"constructor", nil},
}

func TestGet(t *testing.T) {
	for _, table := range getTests {
		if res := cid10.Get(table.input); !reflect.DeepEqual(res, table.expected) {
			t.Errorf("Failing for %q \t Expected: %+v | Received: %+v", table.input, table.expected, res)
		}
	}
}
