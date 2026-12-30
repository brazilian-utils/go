package text_test

import (
	"testing"

	"github.com/brazilian-utils/go/text"
)

var capitalizeTests = []struct {
	input    string
	expected string
}{
	{"esponja vegetal", "Esponja Vegetal"},
	{"JOAQUIM JOSÉ", "Joaquim José"},
	{"fulano de tal", "Fulano de Tal"},
	{"esponja de    aço 60G", "Esponja de Aço 60g"},
	{"de", "De"},
	{"", ""},
	{" ", ""},
	{"  refrigerante 1l", "Refrigerante 1l"},
	{"são paulo\u00a0\t sp", "São Paulo Sp"},

	// Prepositions, only between two words
	{"pão com manteiga", "Pão com Manteiga"},
	{"luiz von schmidt", "Luiz von Schmidt"},
	{"ana as os", "Ana As Os"},
	{"rua a", "Rua A"},
	{"quadra a, lote b", "Quadra A, Lote B"},

	// Company designations and document abbreviations
	{"meu cpf e rg", "Meu CPF e RG"},
	{"cep 01310-100", "CEP 01310-100"},
	{"casa de carnes s/a comércio", "Casa de Carnes S/A Comércio"},
	{"jose de sa", "Jose de Sa"},

	// "ME" only as the last word or before another designation
	{"fulano comércio me", "Fulano Comércio ME"},
	{"fulano me epp", "Fulano ME EPP"},
	{"fulano me s/a", "Fulano ME S/A"},
	{"não me toque", "Não Me Toque"},
	{"diga-me", "Diga-Me"},
	{"fulano ltda-me", "Fulano LTDA-ME"},
	{"fulano comércio ltda-me", "Fulano Comércio LTDA-ME"},
	{"fulano s/a-me", "Fulano S/A-ME"},
	{"fulano ltda-me epp", "Fulano LTDA-ME EPP"},
	{"fulano ltda-me centro", "Fulano LTDA-Me Centro"},
	{"-me", "-Me"},

	// Roman numerals
	{"rua xv de novembro", "Rua XV de Novembro"},
	{"dom pedro xxxix", "Dom Pedro XXXIX"},
	{"eu vi maria", "Eu Vi Maria"},
	{"li mil livros", "Li Mil Livros"},

	// Apostrophes
	{"SANTA BÁRBARA D'OESTE", "Santa Bárbara d'Oeste"},
	{"joão d’ávila", "João d’Ávila"},
	{"rua d", "Rua D"},
	{"bob's", "Bob's"},

	// Punctuation
	{"(empresa) ltda", "(Empresa) LTDA"},
	{"bairro:centro", "Bairro:Centro"},
	{"casa;lote [3]", "Casa;Lote [3]"},
	{"\"joão\" silva", "\"João\" Silva"},

	// State codes
	{"são paulo - sp", "São Paulo - SP"},
	{"são paulo – sp", "São Paulo – SP"},
	{"curitiba, pr", "Curitiba, PR"},
	{"curitiba, se possível", "Curitiba, Se Possível"},

	{"empresa ltda", "Empresa LTDA"},
	{"santana/rs", "Santana/RS"},
}

func TestCapitalize(t *testing.T) {
	for _, table := range capitalizeTests {
		if res := text.Capitalize(table.input); res != table.expected {
			t.Errorf("Failing for %q \t Expected: %q | Received: %q", table.input, table.expected, res)
		}
	}
}

var capitalizeOptionsTests = []struct {
	input    string
	opts     text.CapitalizeOptions
	expected string
}{
	{"empresa ltda", text.CapitalizeOptions{Designations: map[string]bool{"ltda": true}}, "Empresa LTDA"},
	{"meu cpf ltda", text.CapitalizeOptions{Designations: map[string]bool{"Cpf": true}}, "Meu CPF Ltda"},
	{"rua a/b norte", text.CapitalizeOptions{Designations: map[string]bool{"a/b": true}}, "Rua A/B Norte"},
	{"fulano me epp", text.CapitalizeOptions{Designations: map[string]bool{"ME": true}}, "Fulano Me Epp"},
	{"fulano ltda-me", text.CapitalizeOptions{Designations: map[string]bool{"ME": true}}, "Fulano Ltda-ME"},
	{"meu cpf", text.CapitalizeOptions{Designations: map[string]bool{}}, "Meu Cpf"},
	{"casa de pão COM queijo", text.CapitalizeOptions{Prepositions: map[string]bool{"Com": true}}, "Casa De Pão com Queijo"},
	{"casa de pão", text.CapitalizeOptions{Prepositions: map[string]bool{"de": false}}, "Casa De Pão"},
}

func TestCapitalizeOptions(t *testing.T) {
	for _, table := range capitalizeOptionsTests {
		if res := text.Capitalize(table.input, table.opts); res != table.expected {
			t.Errorf("Failing for %q %v \t Expected: %q | Received: %q", table.input, table.opts, table.expected, res)
		}
	}
}

var removeAccentsTests = []struct {
	input    string
	expected string
}{
	{"São Paulo", "Sao Paulo"},
	{"Açaí", "Acai"},
	{"Piauí", "Piaui"},
	{"Brasil", "Brasil"},
	{"São Paulo, SP - 2024!", "Sao Paulo, SP - 2024!"},
	{"", ""},
}

func TestRemoveAccents(t *testing.T) {
	for _, table := range removeAccentsTests {
		if res := text.RemoveAccents(table.input); res != table.expected {
			t.Errorf("Failing for %q \t Expected: %q | Received: %q", table.input, table.expected, res)
		}
	}
}
