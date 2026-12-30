package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

var today = time.Date(2026, 9, 26, 0, 0, 0, 0, time.UTC)

var numerals = strings.Fields("I II III IV V VI VII VIII IX X XI XII XIII XIV XV XVI XVII XVIII XIX XX XXI XXII XXIII XXIV XXV XXVI")

func row(class string, cells ...string) string {
	markup := "<tr>\n"
	for _, cell := range cells {
		markup += `<td colspan="1"><p class="` + class + `">` + cell + "</p></td>\n"
	}
	return markup + "</tr>\n"
}

// page has the markup of the CONFAZ: every goods annex has one item, but
// Anexo II, which has the given rows.
func page(rows string) string {
	text := ""
	for i, numeral := range numerals {
		text += `<p class="A6-1Subtitulo" align="center"> ANEXO ` + numeral + " </p><table>"
		switch i {
		case 0:
			text += row("A9", "ITEM", "NOME DO SEGMENTO", "CÓDIGO DO SEGMENTO")
			for segment := 1; segment <= goodsAnnexes; segment++ {
				text += row("A9", fmt.Sprintf("%02d", segment), fmt.Sprintf("Segmento&nbsp;%d", segment), fmt.Sprintf("%02d", segment))
			}
			text += row("A9-Remissao", "Redação anterior dada pelo Conv. ICMS 1/20") + row("A9", "01", "Nome antigo", "01")
		case 1:
			text += rows
		default:
			text += row("A9", "1.0", fmt.Sprintf("%02d.001.00", i), "1234", "Item;")
		}
		text += "</table>"
	}
	// The annexes after the XXVI repeat goods or are forms.
	return text + `<p class="A6-1Subtitulo" align="center"> ANEXO XXVII </p><table>` +
		row("A9", "1.0", "02.001.00", "1234", "Item") + "</table>" +
		`<p class="A6-1Subtitulo" align="center"> ANEXO XXVIII </p><table></table>`
}

func TestParse(t *testing.T) {
	data, err := parse(page(
		row("A9", "ITEM", "CEST", "NCM/SH", "DESCRIÇÃO")+
			row("A9-Remissao", "Nova redação dada ao item 2.0 pelo Conv. ICMS 1/25, efeitos a partir de 1º.02.25.")+
			row("A9", "2.0", "01.002.00", "1234", "Milho verde &amp; <b>outros</b><!-- x > y -->\n grãos. ")+
			row("A9-Remissao", "Redação original, efeitos até 31.01.25.")+
			row("A9", "2.0", "01.002.00", "1234", "Milho")+
			row("A9-1verde", "2.0", "01.002.00", "1234", "Milho cru")+
			row("A9", "3.0", "01.003.00", "", "REVOGADO")+
			row("A9", "1.0", "01.001.00", "1234", "Peças")), today)
	if err != nil || len(data) != goodsAnnexes+1 {
		t.Fatalf("Expected %d entries | Received: %d, %v", goodsAnnexes+1, len(data), err)
	}
	expected := []entry{
		{"0100100", "Peças", "Segmento 1"},
		{"0100200", "Milho verde & outros grãos", "Segmento 1"},
		{"0200100", "Item", "Segmento 2"},
	}
	if !reflect.DeepEqual(data[:3], expected) {
		t.Errorf("Expected: %q | Received: %q", expected, data[:3])
	}
}

func TestParseErrors(t *testing.T) {
	good := row("A9", "1.0", "01.001.00", "1234", "Peças")
	if _, err := parse(page(good), today); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"no annex":          "<html></html>",
		"an annex less":     strings.Replace(page(good), "ANEXO XXVI ", "", 1),
		"no goods":          page(""),
		"twice in force":    page(good + good),
		"other segment":     page(good + row("A9", "1.0", "02.009.00", "1234", "a")),
		"unknown segment":   page(row("A9", "1.0", "77.001.00", "1234", "a")),
		"no description":    page(row("A9", "1.0", "01.001.00", "1234", " . ")),
		"pending amendment": page(row("A9-Remissao", "Nova redação, efeitos a partir de 1º.01.27.") + good),
		"pending, 4 digits": page(row("A9-Remissao", "Nova redação, efeitos a partir de 01.01.2027.") + good),
		"pending, two days": page(row("A9-Remissao", "Nova redação, efeitos 27.09.26. a 31.08.28") + good),
	} {
		if data, err := parse(content, today); err == nil {
			t.Errorf("Failing for %s \t Expected an error | Received %d entries", name, len(data))
		}
	}
}
