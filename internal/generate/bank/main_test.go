package main

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	const bb = "00000000,BCO DO BRASIL S.A.,1,Sim,RSFN,Banco do Brasil S.A.,22/04/2002\n"
	data, err := parse([]byte("\ufeff" + header + "\r\n" +
		"00122327,SANTINVEST S.A. - CFI,539,Não,RSFN,\"SANTINVEST S.A. - CREDITO, FINANCIAMENTO \",17/04/2023\r\n" +
		"00038121,Selic,n/a,Não,RSFN,Banco Central do Brasil - Selic,22/04/2002\r\n" +
		"00038122,Zero,000,Não,RSFN,Zero,22/04/2002\r\n" + bb))
	expected := []entry{{"001", "00000000", "Banco do Brasil S.A."}, {"539", "00122327", "SANTINVEST S.A. - CREDITO, FINANCIAMENTO"}}
	if err != nil || !reflect.DeepEqual(data, expected) {
		t.Errorf("Expected: %q | Received: %q, %v", expected, data, err)
	}
	if out := missing(expected, expected[1:]); !reflect.DeepEqual(out, []string{"001"}) {
		t.Errorf("Received: %q", out)
	}

	for _, csv := range []string{
		"",
		"<html></html>",
		header + "\n" + bb + bb,
		header + "\n0,BB,1,Sim,RSFN,Banco,22/04/2002\n",
		header + "\n00000000,BB,1,Sim,RSFN,,22/04/2002\n",
		header + "\n00000000,BB,1\n",
	} {
		if data, err := parse([]byte(csv)); err == nil {
			t.Errorf("Failing for %q \t Expected an error | Received: %q", csv, data)
		}
	}
}
