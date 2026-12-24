package main

import (
	"reflect"
	"testing"

	"github.com/brazilian-utils/go/internal/generate"
)

func TestParse(t *testing.T) {
	data, err := parse([]byte("CODIGO;TITULO\r\n010110;b\r\n010105;Oficial general da aeron\xe1utica\r\n\r\n"))
	expected := []entry{{"010105", "Oficial general da aeronáutica"}, {"010110", "b"}}
	if err != nil || !reflect.DeepEqual(data, expected) {
		t.Errorf("Expected: %q | Received: %q, %v", expected, data, err)
	}
	for _, csv := range []string{"", "<html>", "CODIGO;TITULO\n10105;a\n", "CODIGO;TITULO\n010105;\n", "CODIGO;TITULO\n010105\n", "CODIGO;TITULO\n010105;a\n010105;b\n"} {
		if data, err := parse([]byte(csv)); err == nil {
			t.Errorf("Failing for %q \t Expected an error | Received: %q", csv, data)
		}
	}
	if data, err := parse(occupations); err != nil || len(data) < minimum {
		t.Errorf("the CSV of the repository has %d occupations, %v", len(data), err)
	}
}

// TestDataFile checks that data.json is what the CSV of the repository gives.
func TestDataFile(t *testing.T) {
	official, err := parse(occupations)
	if err != nil {
		t.Fatal(err)
	}
	var table file
	if err := generate.Load("../../../cbo/data.json", &table); err != nil {
		t.Fatal(err)
	}
	if table.Count != len(official) || !reflect.DeepEqual(table.Data, official) {
		t.Errorf("cbo/data.json is not the table of the CSV; run go generate ./cbo")
	}
}
