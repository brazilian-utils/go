package generate

import (
	"archive/zip"
	"bytes"
	"reflect"
	"testing"
)

func workbook(t *testing.T, sheet string) []byte {
	t.Helper()
	parts := map[string]string{
		"xl/workbook.xml":            `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Um &amp; dois" sheetId="1" r:id="rId7"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships><Relationship Id="rId7" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/sharedStrings.xml":       `<sst><si><t>Código</t></si><si><r><t>a </t></r><r><t>b</t></r><rPh><t>x</t></rPh></si></sst>`,
		"xl/worksheets/sheet1.xml":   `<worksheet><sheetData>` + sheet + `</sheetData></worksheet>`,
	}
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	for name, content := range parts {
		file, err := archive.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = file.Write([]byte(content))
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestReadXlsx(t *testing.T) {
	sheets, err := ReadXlsx(workbook(t, `<row r="1"><c r="A1" t="s"><v>0</v></c><c r="C1" t="s"><v>1</v></c></row><row r="3"><c r="AA3" t="inlineStr"><is><t>z</t></is></c><c r="AB3"><v>46000</v></c></row>`))
	last := make([]string, 28)
	last[26], last[27] = "z", "46000"
	expected := []Sheet{{"Um & dois", [][]string{{"Código", "", "a b"}, nil, last}}}
	if err != nil || !reflect.DeepEqual(sheets, expected) {
		t.Errorf("Expected: %q | Received: %q, %v", expected, sheets, err)
	}

	for _, sheet := range []string{
		`<row r="1"><c r="A1" t="s"><v>9</v></c></row>`,
		`<row r="1"><c r="ZZZZ1"><v>1</v></c></row>`,
		`<row r="1"><c r="1"><v>1</v></c></row>`,
		`<row r="2"/><row r="1"/>`,
		`<row r="1">`,
	} {
		if sheets, err := ReadXlsx(workbook(t, sheet)); err == nil {
			t.Errorf("Failing for %s \t Expected an error | Received: %q", sheet, sheets)
		}
	}
	if _, err := ReadXlsx([]byte("<html>")); err == nil {
		t.Error("a page was read as a workbook")
	}
}
