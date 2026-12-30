// Package apicontract_test runs the brazilian-utils API contract suite (vendored in
// ../api-contract, see its README.md) against this library.
//
// The registry states which function of this library implements each contract
// function. Adding a function to the library = implementing it + one registry line.
//
//	go test ./apicontract/                          # run the suite
//	go test ./apicontract/ -v -run 'TestContract/cpf.isValid'
//	API_CONTRACT_NETWORK=1 go test ./apicontract/   # also run network functions
//	API_CONTRACT_NO_SKIP=1 go test ./apicontract/   # ignore skip.json (see what is fixed)
package apicontract_test

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// ---- suite format ----

type expect struct {
	Returns   json.RawMessage `json:"returns"` // present-but-null is kept as "null"
	Throws    bool            `json:"throws"`
	Matches   *string         `json:"matches"`
	Satisfies *string         `json:"satisfies"`
}

type testCase struct {
	ID     string `json:"id"`
	Args   []any  `json:"args"`
	Expect expect `json:"expect"`
	Repeat int    `json:"repeat"`
}

type function struct {
	ID      string     `json:"id"`
	Network bool       `json:"network"`
	Cases   []testCase `json:"cases"`
}

type domainFile struct {
	Domain    string     `json:"domain"`
	Functions []function `json:"functions"`
}

// contractDir finds api-contract/ from this file's location, whatever the working directory.
func contractDir(t *testing.T) string {
	t.Helper()
	var starts []string
	if _, file, _, ok := runtime.Caller(0); ok {
		starts = append(starts, filepath.Dir(file))
	}
	if wd, err := os.Getwd(); err == nil {
		starts = append(starts, wd)
	}
	for _, dir := range starts {
		for {
			candidate := filepath.Join(dir, "api-contract")
			if _, err := os.Stat(filepath.Join(candidate, "cases", "index.json")); err == nil {
				return candidate
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	t.Fatal("api-contract/cases/index.json not found above " + strings.Join(starts, ", "))
	return ""
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

func loadSuite(t *testing.T) (functions []function, skips map[string]string) {
	t.Helper()
	dir := contractDir(t)
	files, err := filepath.Glob(filepath.Join(dir, "cases", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(files)
	for _, f := range files {
		if base := filepath.Base(f); base == "index.json" || base == "equality.json" {
			continue
		}
		var d domainFile
		readJSON(t, f, &d)
		functions = append(functions, d.Functions...)
	}
	skips = map[string]string{}
	readJSON(t, filepath.Join(dir, "skip.json"), &skips)
	return functions, skips
}

// ---- calling and comparing ----

// call runs a registry entry and returns the result in its JSON form. A panic in the
// library counts as a failed call; args that do not fit its parameters are badArgs.
func call(fn any, args []any) (result any, badArgs string, callErr error) {
	defer func() {
		if r := recover(); r != nil {
			if ae, ok := r.(argError); ok {
				badArgs = string(ae)
				return
			}
			callErr = fmt.Errorf("panic: %v", r)
		}
	}()
	v, err := invoke(fn, args)
	if err != nil {
		return nil, "", err
	}
	return jsonForm(v), "", nil
}

var timeOfDay = regexp.MustCompile(`"(\d{4}-\d{2}-\d{2})T[0-9:.]+(?:Z|[+-]\d{2}:\d{2})"`)

// jsonForm turns a Go value into what encoding/json would decode from its JSON encoding
// (nil, bool, float64, string, []any, map[string]any). A date is its calendar day.
func jsonForm(v any) any {
	data, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("result %#v is not JSON-serializable: %v", v, err))
	}
	data = timeOfDay.ReplaceAll(data, []byte(`"$1"`))
	var out any
	if err := json.Unmarshal(data, &out); err != nil {
		panic(err)
	}
	return out
}

var nonAlnum = regexp.MustCompile(`[^a-z0-9]`)

func normKey(k string) string { return nonAlnum.ReplaceAllString(strings.ToLower(k), "") }

// equal implements the suite's comparison rules (cases/index.json -> comparison) on JSON forms.
func equal(expected, actual any) bool {
	switch e := expected.(type) {
	case nil:
		return actual == nil
	case bool:
		a, ok := actual.(bool)
		return ok && a == e
	case float64:
		a, ok := actual.(float64)
		return ok && math.Abs(a-e) <= 1e-9*math.Max(1, math.Abs(e))
	case string:
		a, ok := actual.(string)
		return ok && a == e
	case []any:
		a, ok := actual.([]any)
		if !ok || len(a) != len(e) {
			return false
		}
		for i := range e {
			if !equal(e[i], a[i]) {
				return false
			}
		}
		return true
	case map[string]any:
		a, ok := actual.(map[string]any)
		if !ok {
			return false
		}
		en, an := map[string]any{}, map[string]any{}
		for k, v := range e {
			en[normKey(k)] = v
		}
		for k, v := range a {
			an[normKey(k)] = v
		}
		for k := range an {
			if _, seen := en[k]; !seen {
				en[k] = nil // absent == null
			}
		}
		for k, v := range en {
			if !equal(v, an[k]) { // a missing key reads as nil
				return false
			}
		}
		return true
	}
	return false
}

func show(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%#v", v)
	}
	return string(data)
}

// check runs one case once and returns why it failed ("" when it passed).
func check(t *testing.T, fn any, c testCase) string {
	result, badArgs, callErr := call(fn, c.Args)
	if badArgs != "" {
		return "registry cannot pass these args: " + badArgs
	}
	ex := c.Expect
	switch {
	case ex.Throws:
		if callErr == nil {
			return "expected an error, got " + show(result)
		}
	case callErr != nil:
		return "unexpected error: " + callErr.Error()
	case ex.Returns != nil:
		var want any
		if err := json.Unmarshal(ex.Returns, &want); err != nil {
			t.Fatal(err)
		}
		if !equal(want, result) {
			return fmt.Sprintf("expected %s, got %s", show(want), show(result))
		}
	case ex.Matches != nil:
		s, ok := result.(string)
		if !ok || !regexp.MustCompile(*ex.Matches).MatchString(s) {
			return fmt.Sprintf("expected a string matching /%s/, got %s", *ex.Matches, show(result))
		}
	case ex.Satisfies != nil:
		ok, bad, err := call(registry[*ex.Satisfies], []any{result})
		if bad != "" || err != nil || ok != true {
			return fmt.Sprintf("%s(%s) is not true", *ex.Satisfies, show(result))
		}
	default:
		t.Fatalf("case %s has no expectation", c.ID)
	}
	return ""
}

// ---- tests ----

func TestContract(t *testing.T) {
	functions, skips := loadSuite(t)
	network := os.Getenv("API_CONTRACT_NETWORK") == "1"
	noSkip := os.Getenv("API_CONTRACT_NO_SKIP") == "1"
	for _, f := range functions {
		fn, implemented := registry[f.ID]
		for _, c := range f.Cases {
			t.Run(c.ID, func(t *testing.T) {
				switch {
				case !implemented:
					t.Skip("not implemented")
				case f.Network && !network:
					t.Skip("network (set API_CONTRACT_NETWORK=1)")
				case skips[c.ID] != "" && !noSkip:
					t.Skip(skips[c.ID])
				case c.Expect.Satisfies != nil && registry[*c.Expect.Satisfies] == nil:
					t.Skip(*c.Expect.Satisfies + " not implemented")
				}
				for i := 0; i < max(c.Repeat, 1); i++ {
					if why := check(t, fn, c); why != "" {
						t.Fatalf("run %d: %s", i+1, why)
					}
				}
			})
		}
	}
}

// TestRegistryIDsExist fails on registry entries the suite does not know (typo or rename).
func TestRegistryIDsExist(t *testing.T) {
	functions, _ := loadSuite(t)
	known := map[string]bool{}
	for _, f := range functions {
		known[f.ID] = true
	}
	for id := range registry {
		if !known[id] {
			t.Errorf("registry entry %q is not a contract function", id)
		}
	}
}

// TestEquality proves equal() compares like every other lib's harness.
func TestEquality(t *testing.T) {
	var pairs []struct {
		Expected any    `json:"expected"`
		Actual   any    `json:"actual"`
		Equal    bool   `json:"equal"`
		Why      string `json:"why"`
	}
	readJSON(t, filepath.Join(contractDir(t), "cases", "equality.json"), &pairs)
	if len(pairs) == 0 {
		t.Fatal("equality.json has no pairs")
	}
	for _, p := range pairs {
		if got := equal(p.Expected, p.Actual); got != p.Equal {
			t.Errorf("%s: equal(%s, %s) = %v, want %v", p.Why, show(p.Expected), show(p.Actual), got, p.Equal)
		}
	}
}
