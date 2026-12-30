package main

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	data, err := parse([]byte("NBS 2.0;DESCRI\xc7\xc3O\r\n1.01;Servi\xe7os de constru\xe7\xe3o\r\n1.0101.11.00;\"Servi\xe7os  de\n \"\"obra\"\"\"\r\n1.0101.12.00;Outros; demais \r\n"))
	expected := []entry{{Code: "101011100", Description: `Serviços de "obra"`}, {Code: "101011200", Description: "Outros; demais"}}
	if err != nil || !reflect.DeepEqual(data, expected) {
		t.Errorf("Expected: %q | Received: %q, %v", expected, data, err)
	}
	for _, csv := range []string{
		"",
		"<html></html>",
		"NBS 3.0;DESCRI\xc7\xc3O\n1.0101.11.00;a\n",
		"NBS 2.0;DESCRI\xc7\xc3O\n1.0101.11.00;\n",
		"NBS 2.0;DESCRI\xc7\xc3O\n1.0101.11.00;a\n1.0101.11.00;b\n",
		"NBS 2.0;DESCRI\xc7\xc3O\n1.0101.11.00\n",
	} {
		if data, err := parse([]byte(csv)); err == nil {
			t.Errorf("Failing for %q \t Expected an error | Received: %q", csv, data)
		}
	}
}
