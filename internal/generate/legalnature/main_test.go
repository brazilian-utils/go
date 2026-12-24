package main

import (
	"bytes"
	"compress/zlib"
	"reflect"
	"testing"
)

func pdf(t *testing.T, content string) []byte {
	t.Helper()
	var stream bytes.Buffer
	writer := zlib.NewWriter(&stream)
	_, _ = writer.Write([]byte(content))
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	image := "%PDF-1.5\n1 0 obj <<>>\nstream\r\nnot compressed\r\nendstream\n"
	return append(append([]byte(image+"2 0 obj <<>>\nstream\r\n"), stream.Bytes()...), "\r\nendstream\nendobj"...)
}

func TestParse(t *testing.T) {
	data, err := parse(pdf(t, `
BT /F1 9 Tf 1 0 0 1 56.6 700.12 Tm [(1. Administra)-3(\347\343o)] TJ ET
BT 1 0 0 1 90 600.01 Tm [(206)3(-)] TJ ET
BT 1 0 0 1 120 600.04 Tm [(2 - Sociedade \(LTDA\) )4( Empres)] TJ ET
BT 1 0 0 1 160 600 Tm (`+"\xe1"+`ria) Tj ET
BT 1 0 0 1 90 650 Tm (101-5 - \323rg\343o) Tj ET
BT 1 0 0 1 90 500 Tm (327-1 - Frente Plebiscit\341ria ou Referendaria) Tj ET
BT (no position) Tj ET`))
	expected := []entry{
		{"1015", "Órgão", category{"1", "Administração Pública"}, false},
		{"2062", "Sociedade (LTDA) Empresária", category{"2", "Entidades Empresariais"}, false},
		{"3271", "Frente Plebiscitária ou Referendária", category{"3", "Entidades sem Fins Lucrativos"}, false},
	}
	if err != nil || !reflect.DeepEqual(data, expected) {
		t.Errorf("Expected: %+v | Received: %+v, %v", expected, data, err)
	}

	for _, content := range []string{
		"BT 1 0 0 1 90 650 Tm (901-5 - a) Tj ET",
		"BT 1 0 0 1 90 650 Tm (101-5 - a) Tj ET BT 1 0 0 1 90 640 Tm (101-5 - b) Tj ET",
	} {
		if data, err := parse(pdf(t, content)); err == nil {
			t.Errorf("Failing for %q \t Expected an error | Received: %+v", content, data)
		}
	}
	if data, err := parse([]byte("<html></html>")); err != nil || data != nil {
		t.Errorf("Expected no legal nature | Received: %+v, %v", data, err)
	}
}
