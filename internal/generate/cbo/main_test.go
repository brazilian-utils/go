package main

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	data, err := parse([]byte("CODIGO;TITULO\r\n010105;Oficial general da aeron\xe1utica\r\n\r\n"))
	expected := []entry{{"010105", "Oficial general da aeronáutica"}}
	if err != nil || !reflect.DeepEqual(data, expected) {
		t.Errorf("Expected: %q | Received: %q, %v", expected, data, err)
	}
	for _, csv := range []string{"", "<html>", "CODIGO;TITULO\n10105;a\n", "CODIGO;TITULO\n010105;\n", "CODIGO;TITULO\n010105\n"} {
		if data, err := parse([]byte(csv)); err == nil {
			t.Errorf("Failing for %q \t Expected an error | Received: %q", csv, data)
		}
	}
	if data, err := parse(occupations); err != nil || len(data) < minimum {
		t.Errorf("the CSV of the repository has %d occupations, %v", len(data), err)
	}
}

func TestMerge(t *testing.T) {
	current := []entry{{"000002", "b"}, {"000003", "c"}, {"000004", "d"}}
	data, dropped, reworded := merge(current, []entry{{"000001", "a"}, {"000003", "C"}, {"000004", "d"}})
	expected := []entry{{"000001", "a"}, {"000002", "b"}, {"000003", "c"}, {"000004", "d"}}
	if !reflect.DeepEqual(data, expected) || dropped != 1 || reworded != 1 {
		t.Errorf("Expected: %q, 1, 1 | Received: %q, %d, %d", expected, data, dropped, reworded)
	}
	if again, _, _ := merge(data, data); !reflect.DeepEqual(again, data) {
		t.Errorf("Expected: %q | Received: %q", data, again)
	}
}
