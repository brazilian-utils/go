// Package bank provides lookups over the Brazilian banks that carry a
// COMPE code, published by Banco Central do Brasil in the STR
// participants list.
package bank

import (
	_ "embed"
	"encoding/json"
	"math"

	"github.com/brazilian-utils/go/helpers"
)

//go:generate go run ../internal/generate/bank

//go:embed data.json
var rawData []byte

// Bank is one COMPE-bearing STR participant.
type Bank struct {
	Code string `json:"code"`
	ISPB string `json:"ispb"`
	Name string `json:"name"`
}

type sourceFile struct {
	Data []Bank `json:"data"`
}

var (
	all    []Bank
	byCode map[string]Bank
	byISPB map[string]Bank
)

func init() {
	var src sourceFile
	if err := json.Unmarshal(rawData, &src); err != nil {
		panic("bank: failed to parse embedded data.json: " + err.Error())
	}
	all = src.Data

	byCode = make(map[string]Bank, len(all))
	byISPB = make(map[string]Bank, len(all))
	for _, b := range all {
		byCode[b.Code] = b
		byISPB[b.ISPB] = b
	}
}

// List returns every bank with a COMPE code.
func List() []Bank {
	result := make([]Bank, len(all))
	copy(result, all)
	return result
}

// GetByCode looks a bank up by its 3-digit COMPE code, given as a string or a
// non-negative integer. Characters other than digits are ignored and leading
// zeros may be missing: 1, "1" and "0-01" are all "001". Returns nil when no
// bank has that code.
func GetByCode(code interface{}) *Bank {
	raw, ok := codeText(code)
	if !ok {
		return nil
	}
	return find(byCode, helpers.OnlyNumbers(raw), 3)
}

// GetByIspb looks a bank up by its 8-digit ISPB, given as a string or a
// non-negative integer. Characters other than letters and digits are ignored
// and leading zeros may be missing. Returns nil when no bank with a COMPE code
// has that ISPB.
func GetByIspb(value interface{}) *Bank {
	raw, ok := codeText(value)
	if !ok {
		return nil
	}
	return find(byISPB, helpers.OnlyAlphanumeric(raw), 8)
}

func find(banks map[string]Bank, key string, size int) *Bank {
	if key == "" {
		return nil
	}
	b, ok := banks[helpers.PadLeft(key, size)]
	if !ok {
		return nil
	}
	return &b
}

// codeText is helpers.LookupString, plus the float64 that encoding/json gives
// for a whole number.
func codeText(value interface{}) (string, bool) {
	if f, ok := value.(float64); ok && f == math.Trunc(f) && math.Abs(f) <= helpers.MaxSafeInteger {
		value = int64(f)
	}
	return helpers.LookupString(value)
}

// IsValidCode reports whether code is a known COMPE code (used by
// bankaccount to validate a bank code).
func IsValidCode(code string) bool {
	_, ok := byCode[code]
	return ok
}
