package main

import (
	"archive/zip"
	"bytes"
	"reflect"
	"testing"
)

func archive(t *testing.T, name, content string) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	file, err := writer.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = file.Write([]byte("\ufeff" + content))
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestParse(t *testing.T) {
	const row = "1100015;RO;Rondônia;\"Alta Floresta D'Oeste\";69;01/01/2000;;;Sim\r\n"
	const old = "1100015;RO;Rondônia;\"Alta Floresta D'Oeste\";68;01/01/1990;31/12/1999;;Não\r\n"
	expected := map[string]int{"1100015": 69}
	for _, name := range []string{tableName, "pgcn/" + tableName} {
		data, err := parse(archive(t, name, header+"\r\n"+old+row))
		if err != nil || !reflect.DeepEqual(data, expected) {
			t.Errorf("Failing for %s \t Expected: %v | Received: %v, %v", name, expected, data, err)
		}
	}

	for name, raw := range map[string][]byte{
		"not an archive": []byte("<html>"),
		"no CSV":         archive(t, "a.csv", header+"\n"+row),
		"other header":   archive(t, tableName, "A;B\n1;2\n"),
		"two in force":   archive(t, tableName, header+"\n"+row+row),
		"bad DDD":        archive(t, tableName, header+"\n1100015;RO;Rondônia;x;70;;;;Sim\n"),
		"bad state":      archive(t, tableName, header+"\n1100015;RO;Rondônia;x;69;;;;S\n"),
	} {
		if data, err := parse(raw); err == nil {
			t.Errorf("Failing for %s \t Expected an error | Received: %v", name, data)
		}
	}
}
