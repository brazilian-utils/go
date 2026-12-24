package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/brazilian-utils/go/internal/generate"
)

func TestFindWorkbook(t *testing.T) {
	const old = "https://www.gov.br/nfse/a/anexo_b-nbs2-lista_servico_nacional-snnfse-v1-00-20251210.xlsx"
	const current = "https://www.gov.br/nfse/a/anexo-b-nbs2-lista-servico-nacional-snnfse-v1.01-20260122.xlsx"
	tests := []struct{ content, link string }{
		{`<a href="` + old + `">B</a>`, old},
		{`<a href="/nfse/a/anexo_b-nbs2-lista_servico_nacional.xlsx/view">B</a>`, "https://www.gov.br/nfse/a/anexo_b-nbs2-lista_servico_nacional.xlsx"},
		{strings.ReplaceAll(`{"@id":"`+current+`"},{"@id":"`+old+`"}`, "/", `\u002F`), current},
		{strings.ReplaceAll(`href=\"`+current+`\" target`, "/", `\u002F`), current},
	}
	for _, table := range tests {
		link, name, err := findWorkbook(table.content)
		if err != nil || link != table.link+"/@@download/file" || !strings.HasSuffix(table.link, "/"+name) {
			t.Errorf("Failing for %s \t Expected: %s | Received: %s, %s, %v", table.content, table.link, link, name, err)
		}
	}
	if link, _, err := findWorkbook(`<a href="/anexo_a.xlsx">`); err == nil {
		t.Errorf("Expected an error | Received: %s", link)
	}
}

func TestParse(t *testing.T) {
	head := strings.Split(header, "|")
	data, err := parse([]generate.Sheet{{Name: "NBS"}, {Name: sheet, Rows: [][]string{
		head,
		{"", "1", "0", "0", "Serviços de informática"},
		{"", "1", "1", "0", "Análise  de\nsistemas. "},
		{"010101", "1", "1", "1", "Análise"},
		{"", "10", "5", "0", "Agenciamento."},
		{"", "99", "1", "0", "Sem ISSQN"},
	}}})
	expected := []entry{{Code: "0101", Description: "Análise de sistemas."}, {Code: "1005", Description: "Agenciamento."}}
	if err != nil || !reflect.DeepEqual(data, expected) {
		t.Errorf("Expected: %q | Received: %q, %v", expected, data, err)
	}
	for _, sheets := range [][]generate.Sheet{
		nil,
		{{Name: sheet}},
		{{Name: sheet, Rows: [][]string{{"ITEM"}}}},
		{{Name: sheet, Rows: [][]string{head, {"", "x", "1", "0", "a"}}}},
		{{Name: sheet, Rows: [][]string{head, {"", "1", "1", "0", ""}}}},
		{{Name: sheet, Rows: [][]string{head, {"", "1", "1", "0", "a"}, {"", "1", "1", "0", "b"}}}},
	} {
		if data, err := parse(sheets); err == nil {
			t.Errorf("Failing for %q \t Expected an error | Received: %q", sheets, data)
		}
	}
}
