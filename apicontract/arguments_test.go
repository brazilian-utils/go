package apicontract_test

import (
	"fmt"
	"math"
	"reflect"
	"time"

	"github.com/brazilian-utils/go/date"
	"github.com/brazilian-utils/go/number"
)

// argError is the panic of args that do not fit the parameters of a function: a
// harness error, not a failed call.
type argError string

// fieldNames has the fields that are named differently in the contract, by
// normKey. They are the ones of libs/brazilian-utils-go.json, in the docs.
var fieldNames = map[string]string{
	"BusinessDayOptions.IncludeOptionalHolidays": "includeoptional",
	"BusinessDayOptions.UF":                      "statecode",
	"CapitalizeOptions.Designations":             "uppercasewords",
	"CapitalizeOptions.Prepositions":             "lowercasewords",
	"IsHolidayOptions.Date":                      "targetdate",
	"IsHolidayOptions.UF":                        "statecode",
	"IsValidOptions.Kinds":                       "accept",
	"IsValidOptions.MobileVersion":               "version",
	"IsValidOptions.Types":                       "accept",
	"IsValidParams.State":                        "statecode",
	"ListByCategoryOptions.IncludeRetired":       "includelegacy",
	"ListOptions.IncludeRetired":                 "includelegacy",
}

// orNil makes a function that returns "" when it has no result return nil, as
// the contract does.
func orNil(fn any) any {
	v := reflect.ValueOf(fn)
	return reflect.MakeFunc(
		reflect.FuncOf(paramTypes(v.Type()), []reflect.Type{reflect.TypeFor[*string]()}, v.Type().IsVariadic()),
		func(in []reflect.Value) []reflect.Value {
			var out []reflect.Value
			if v.Type().IsVariadic() {
				out = v.CallSlice(in)
			} else {
				out = v.Call(in)
			}
			var result *string
			if s := out[0].String(); s != "" {
				result = &s
			}
			return []reflect.Value{reflect.ValueOf(result)}
		}).Interface()
}

func paramTypes(fn reflect.Type) []reflect.Type {
	types := make([]reflect.Type, fn.NumIn())
	for i := range types {
		types[i] = fn.In(i)
	}
	return types
}

// invoke calls a function of the library with JSON args.
func invoke(fn any, args []any) (any, error) {
	v := reflect.ValueOf(fn)
	t := v.Type()
	required := t.NumIn()
	if t.IsVariadic() {
		required--
	}

	var in []reflect.Value
	for i, arg := range args {
		switch {
		case i < required:
			in = append(in, argument(arg, t.In(i)))
		case t.IsVariadic() && arg == nil:
			// An option that is null is one that was not given.
		case t.IsVariadic():
			in = append(in, argument(arg, t.In(required).Elem()))
		default:
			panic(argError(fmt.Sprintf("%d args for %d parameters", len(args), required)))
		}
	}
	if len(in) < required {
		panic(argError(fmt.Sprintf("argument %d is missing", len(in)+1)))
	}

	out := v.Call(in)
	if last := out[len(out)-1]; len(out) > 1 && !last.IsZero() {
		if err, ok := last.Interface().(error); ok {
			return nil, err
		}
	}
	return out[0].Interface(), nil
}

// argument turns a decoded JSON value into a Go value of type t.
func argument(value any, t reflect.Type) reflect.Value {
	unfit := argError(fmt.Sprintf("%#v does not fit %s", value, t))

	// {"$date": "2024-01-02"} is a date.
	if object, ok := value.(map[string]any); ok {
		if day, ok := object["$date"].(string); ok {
			parsed, err := time.Parse(time.DateOnly, day)
			if err != nil || !reflect.TypeOf(parsed).AssignableTo(t) {
				panic(unfit)
			}
			return reflect.ValueOf(parsed)
		}
	}
	if t == reflect.TypeFor[time.Time]() {
		panic(unfit)
	}

	switch t.Kind() {
	case reflect.Interface:
		if value == nil {
			return reflect.Zero(t)
		}
		if n, ok := value.(float64); ok && n == math.Trunc(n) && math.Abs(n) < 1<<63 {
			return reflect.ValueOf(int64(n))
		}
		return reflect.ValueOf(value)
	case reflect.Pointer:
		if value == nil {
			return reflect.Zero(t)
		}
		pointer := reflect.New(t.Elem())
		pointer.Elem().Set(argument(value, t.Elem()))
		return pointer
	case reflect.Int, reflect.Int64:
		if n, ok := value.(float64); ok && n == math.Trunc(n) {
			return reflect.ValueOf(int64(n)).Convert(t)
		}
	case reflect.Slice:
		if items, ok := value.([]any); ok {
			slice := reflect.MakeSlice(t, 0, len(items))
			for _, item := range items {
				slice = reflect.Append(slice, argument(item, t.Elem()))
			}
			return slice
		}
	case reflect.Map:
		// Sets of words, such as the ones of text.CapitalizeOptions.
		if items, ok := value.([]any); ok && t.Elem().Kind() == reflect.Bool {
			set := reflect.MakeMap(t)
			for _, item := range items {
				set.SetMapIndex(argument(item, t.Key()), reflect.ValueOf(true))
			}
			return set
		}
	case reflect.Struct:
		if fields, ok := value.(map[string]any); ok {
			return structArgument(fields, t)
		}
	default:
		if value != nil && reflect.TypeOf(value).Kind() == t.Kind() {
			return reflect.ValueOf(value).Convert(t)
		}
	}
	panic(unfit)
}

func structArgument(values map[string]any, t reflect.Type) reflect.Value {
	result := reflect.New(t).Elem()
	for key, value := range values {
		index := -1
		for i := range t.NumField() {
			name, renamed := fieldNames[t.Name()+"."+t.Field(i).Name]
			if !renamed {
				name = normKey(t.Field(i).Name)
			}
			if name == normKey(key) {
				index = i
			}
		}
		if index < 0 {
			panic(argError(fmt.Sprintf("%s has no field for %s", t, key)))
		}
		result.Field(index).Set(argument(value, t.Field(index).Type))
		// HasX tells a zero X from an X that was not given.
		if has := result.FieldByName("Has" + t.Field(index).Name); has.IsValid() {
			has.SetBool(true)
		}
	}
	return result
}

// The functions below adapt the ones whose parameters have another shape in Go.

type holidaysParams struct {
	Year      int
	StateCode *string
}

func getHolidays(params holidaysParams) []date.Holiday {
	if params.StateCode == nil {
		return date.GetHolidays(params.Year)
	}
	return date.GetHolidays(params.Year, *params.StateCode)
}

type convertToWordsOptions struct {
	Gender string
}

func convertToWords(value float64, opts ...convertToWordsOptions) string {
	feminine := len(opts) > 0 && opts[0].Gender == "feminine"
	return number.ConvertToWords(value, number.ConvertToWordsOptions{Feminine: feminine})
}
