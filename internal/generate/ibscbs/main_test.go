package main

import (
	"reflect"
	"testing"
	"time"

	"github.com/brazilian-utils/go/internal/generate"
)

func TestNewestTable(t *testing.T) {
	const page = `
<a href="exibirArquivo.aspx?conteudo=AAA="><span class="tituloConteudo">Tabela de C&#243;digo de Classifica&#231;&#227;o Tribut&#225;ria do IBS/CBS</span> - Publicada em 10/12/2025</a>
<a target="_blank" href="exibirArquivo.aspx?conteudo=B b+/4=">
	<span>Tabela de Classificação Tributária do IBS e CBS</span> - Publicada em 23/06/2026</a>
<a href="exibirArquivo.aspx?conteudo=CCC=">Tabela NCM - Publicada em 01/07/2026</a>`
	source, title, err := newestTable(page)
	if err != nil || source != portal+"exibirArquivo.aspx?conteudo=B+b+/4=" || title != "Tabela de Classificação Tributária do IBS e CBS - Publicada em 23/06/2026" {
		t.Errorf("Received: %s, %s, %v", source, title, err)
	}
	if source, _, err := newestTable("<html></html>"); err == nil {
		t.Errorf("Expected an error | Received: %s", source)
	}
}

var (
	today     = time.Date(2026, 9, 26, 15, 0, 0, 0, time.UTC)
	cstRows   = [][]string{{"CST-IBS/CBS", "Descrição  CST-IBS/CBS"}, {"200", "Alíquota\nreduzida"}, {"000", "Tributação integral"}}
	classHead = []string{"CST-IBS/CBS", "Descrição CST-IBS/CBS", "cClassTrib", "Nome cClassTrib", "Descrição cClassTrib", "dIniVig", "dFimVig"}
)

func parseRow(rows ...[]string) ([]cst, []classification, error) {
	return parse([]generate.Sheet{{Name: "CST", Rows: cstRows}, {Name: "vazia"}, {Name: "cClassTrib", Rows: append([][]string{classHead}, rows...)}}, today)
}

func TestParse(t *testing.T) {
	csts, classifications, err := parseRow(
		[]string{"200", "Alíquota zero", "200002", "Nome 2", "Texto  2", "46023", "46291"}, // until today
		[]string{"000", "Tributação integral", "000001", "Nome", "Texto"},
		[]string{"200", "Alíquota zero", "200003", "Nome 3", "Texto 3", "46023", "46290"}, // until yesterday
		[]string{"200", "Alíquota zero", "200004", "Nome 4", "Texto 4", "46292"},          // from tomorrow
		[]string{},
	)
	expectedCsts := []cst{{"000", "Tributação integral"}, {"200", "Alíquota reduzida"}}
	expected := []classification{{"000001", "000", "Nome", "Texto"}, {"200002", "200", "Nome 2", "Texto 2"}}
	if err != nil || !reflect.DeepEqual(csts, expectedCsts) || !reflect.DeepEqual(classifications, expected) {
		t.Errorf("Expected: %q, %q | Received: %q, %q, %v", expectedCsts, expected, csts, classifications, err)
	}
}

func TestParseErrors(t *testing.T) {
	row := []string{"000", "a", "000001", "Nome", "Texto"}
	for name, rows := range map[string][][]string{
		"malformed":   {{"000", "a", "00001", "Nome", "Texto"}},
		"twice":       {row, row},
		"other CST":   {{"200", "a", "000001", "Nome", "Texto"}},
		"unknown CST": {{"999", "a", "999001", "Nome", "Texto"}},
		"no name":     {{"000", "a", "000001", "", "Texto"}},
		"bad date":    {{"000", "a", "000001", "Nome", "Texto", "", "31/12/2026"}},
		"bad CST":     {{"00", "a"}},
	} {
		if csts, classifications, err := parseRow(rows...); err == nil {
			t.Errorf("Failing for %s \t Expected an error | Received: %q, %q", name, csts, classifications)
		}
	}
}
