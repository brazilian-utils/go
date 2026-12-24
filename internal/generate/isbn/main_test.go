package main

import (
	"reflect"
	"strings"
	"testing"
)

const message = `<?xml version="1.0" encoding="utf-8"?>
<!DOCTYPE ISBNRangeMessage [<!ELEMENT Range (#PCDATA) >]>
<ISBNRangeMessage><MessageDate>Sun, 27 Sep 2026 17:19:35 BST</MessageDate>
<EAN.UCCPrefixes><EAN.UCC><Prefix>978</Prefix><Agency>International ISBN Agency</Agency><Rules>
<Rule><Range>0000000-5999999</Range><Length>1</Length></Rule>
<Rule><Range>8000000-9999999</Range><Length>2</Length></Rule></Rules></EAN.UCC></EAN.UCCPrefixes>
<RegistrationGroups><Group><Prefix>978-65</Prefix><Agency>Brazil &amp; co</Agency><Rules>
<Rule><Range>0000000-0199999</Range><Length>2</Length></Rule></Rules></Group></RegistrationGroups></ISBNRangeMessage>`

func TestParse(t *testing.T) {
	table, err := parse([]byte(message))
	prefixes := map[string][]rule{"978": {{5999999, 1}, {7999999, 0}, {9999999, 2}}}
	data := map[string]group{"978-65": {"Brazil & co", []rule{{199999, 2}, {9999999, 0}}}}
	if err != nil || table.Count != 1 || !reflect.DeepEqual(table.Prefixes, prefixes) || !reflect.DeepEqual(table.Data, data) {
		t.Errorf("Expected: %v, %v | Received: %+v, %v", prefixes, data, table, err)
	}
	if !strings.HasPrefix(table.Note, "RangeMessage of Sun, 27 Sep 2026 17:19:35 BST. ") {
		t.Errorf("Received: %q", table.Note)
	}

	for _, raw := range []string{
		"<html></html>",
		"<ISBNRangeMessage></ISBNRangeMessage>",
		strings.Replace(message, "0000000-0199999", "0-0199999", 1),
		strings.Replace(message, "8000000-9999999", "5000000-9999999", 1),
		strings.Replace(message, "<Length>2</Length>", "<Length>8</Length>", 1),
		strings.Replace(message, "Brazil &amp; co", "", 1),
	} {
		if table, err := parse([]byte(raw)); err == nil {
			t.Errorf("Failing for %s \t Expected an error | Received: %+v", raw, table)
		}
	}
}
