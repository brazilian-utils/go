package main

import (
	"archive/zip"
	"bytes"
	"reflect"
	"testing"
)

func archive(t *testing.T, categories, subcategories string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for name, content := range map[string]string{tables[0].name: categories, tables[1].name: subcategories} {
		file, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = file.Write([]byte(content))
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestParse(t *testing.T) {
	const categories = "CAT;CLASSIF;DESCRICAO;DESCRABREV;REFER;EXCLUIDOS;\r\nA00;;C\xf3lera ;A00 Colera;;;\r\nB03;+;Var\xedola [\"small\"];;;;\r\n"
	const subcategories = "SUBCAT;CLASSIF;RESTRSEXO;CAUSAOBITO;DESCRICAO;DESCRABREV;REFER;EXCLUIDOS;\r\nA000;;;;C\xf3lera cl\xe1ssica;;;;\r\nB03;+;;;Var\xedola [\"small\"];;;;\r\nA00-;;;;x;;;;\r\n"
	data, err := parse(archive(t, categories, subcategories))
	expected := append([]entry{{"A00", "Cólera"}, {"A000", "Cólera clássica"}, {"B03", `Varíola ["small"]`}}, additions...)
	if err != nil || !reflect.DeepEqual(data, expected) {
		t.Errorf("Expected: %q | Received: %q, %v", expected, data, err)
	}

	for name, raw := range map[string][]byte{
		"not an archive": []byte("<html>"),
		"no column":      archive(t, "CAT;NOME\nA00;x\n", subcategories),
		"no code":        archive(t, categories, "SUBCAT;DESCRICAO\n"),
		"U07 twice":      archive(t, categories, "SUBCAT;DESCRICAO\nU071;x\n"),
	} {
		if data, err := parse(raw); err == nil {
			t.Errorf("Failing for %s \t Expected an error | Received: %q", name, data)
		}
	}
}
