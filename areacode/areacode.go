// Package areacode provides lookups over the 67 Brazilian DDDs (area
// codes) in use under the Anatel Plano Geral de Numeração.
package areacode

import (
	_ "embed"
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/brazilian-utils/go/helpers"
)

//go:embed data.json
var rawData []byte

// Info is the state/region information for a Brazilian DDD (area code).
type Info struct {
	AreaCode   int      `json:"areaCode"`
	StateCode  string   `json:"stateCode"`
	StateName  string   `json:"stateName"`
	RegionCode string   `json:"regionCode"`
	RegionName string   `json:"regionName"`
	StateCodes []string `json:"stateCodes"`
}

type sourceFile struct {
	Data []Info `json:"data"`
}

var (
	all     []Info
	byCode  map[int]Info
	byState map[string][]int
)

func init() {
	var src sourceFile
	if err := json.Unmarshal(rawData, &src); err != nil {
		panic("areacode: failed to parse embedded data.json: " + err.Error())
	}
	all = src.Data

	byCode = make(map[int]Info, len(all))
	byState = make(map[string][]int)
	for _, info := range all {
		byCode[info.AreaCode] = info
		for _, sc := range info.StateCodes {
			byState[sc] = append(byState[sc], info.AreaCode)
		}
	}
	for sc := range byState {
		sort.Ints(byState[sc])
	}
}

// GetInfo returns the state and region a DDD (area code) belongs to.
// areaCode may be a string, whose other characters are ignored, or a
// non-negative integer. Returns nil for a DDD not in use, a negative or
// non-integer number, or anything else.
func GetInfo(areaCode interface{}) *Info {
	n, ok := readCode(areaCode)
	if !ok {
		return nil
	}
	info, ok := byCode[n]
	if !ok {
		return nil
	}
	info.StateCodes = append([]string{}, info.StateCodes...)
	return &info
}

// ListByState returns every DDD (area code) that serves a state, sorted
// ascending. stateCode is matched case-insensitively. Returns an empty
// list when stateCode is not a Brazilian state.
func ListByState(stateCode string) []int {
	codes, ok := byState[strings.ToUpper(helpers.TrimSpace(stateCode))]
	if !ok {
		return []int{}
	}
	result := make([]int, len(codes))
	copy(result, codes)
	return result
}

// readCode returns the number written in the digits of a string or given as a
// non-negative integer, which may also come as a float64 (a JSON number).
func readCode(value interface{}) (int, bool) {
	if f, ok := value.(float64); ok && f == math.Trunc(f) && math.Abs(f) <= helpers.MaxSafeInteger {
		value = int64(f)
	}
	raw, ok := helpers.LookupString(value)
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(helpers.OnlyNumbers(raw))
	return n, err == nil
}
