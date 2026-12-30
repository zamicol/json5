package jstest_test

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/robertkrimen/otto"
	"github.com/zamicol/json5"
)

// TestJSON5AgainstES5 walks testdata and compares JSON5 decoding with an ES5
// interpreter. otto.Export uses typed slices and integer kinds, and NaN is
// unequal to itself under reflect.DeepEqual, so decoded values are compared
// with decodedEqual rather than DeepEqual.
func TestJSON5AgainstES5(t *testing.T) {
	err := filepath.Walk("../testdata", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("error reading file: %s", err)
			return nil
		}

		parseJSON5 := func() (interface{}, error) {
			var res interface{}
			return res, json5.Unmarshal(data, &res)
		}
		parseJSON := func() (interface{}, error) {
			var res interface{}
			return res, json.Unmarshal(data, &res)
		}
		parseES5 := func() (interface{}, error) {
			vm := otto.New()
			_, err := vm.Run("x=" + string(data))
			if err != nil {
				return nil, err
			}
			v, err := vm.Get("x")
			if err != nil {
				return nil, err
			}
			return v.Export()
		}

		t.Logf("file: %s", path)
		switch filepath.Ext(path) {
		case ".json5":
			es5d, err := parseES5()
			if err != nil {
				t.Errorf("unexpected error from ES5 decoder: %s", err)
				return nil
			}
			j5d, err := parseJSON5()
			if err != nil {
				t.Errorf("unexpected error from json5 decoder: %s", err)
				return nil
			}
			if !decodedEqual(j5d, es5d) {
				t.Errorf("data is not equal\njson5: %#v\nes5:   %#v", j5d, es5d)
				return nil
			}
		case ".js":
			if _, err := parseJSON(); err == nil {
				t.Errorf("expected JSON parsing to fail")
				return nil
			}
			if _, err := parseES5(); err != nil {
				t.Errorf("unexected error from ES5 decoder: %s", err)
				return nil
			}
			if _, err := parseJSON5(); err == nil {
				t.Errorf("expected JSON5 parsing to fail")
				return nil
			}
		}

		return nil
	})
	if err != nil {
		t.Errorf("walking testdata: %s", err)
	}
}

func decodedEqual(a, b interface{}) bool {
	return valuesEqual(reflect.ValueOf(a), reflect.ValueOf(b))
}

func valuesEqual(a, b reflect.Value) bool {
	a = unwrapInterface(a)
	b = unwrapInterface(b)
	if !a.IsValid() || !b.IsValid() {
		return a.IsValid() == b.IsValid()
	}

	if isNilable(a) && a.IsNil() || isNilable(b) && b.IsNil() {
		return isNilable(a) && a.IsNil() && isNilable(b) && b.IsNil()
	}

	if isNumber(a) && isNumber(b) {
		af, bf := toFloat(a), toFloat(b)
		if math.IsNaN(af) && math.IsNaN(bf) {
			return true
		}
		return af == bf
	}

	switch a.Kind() {
	case reflect.Slice, reflect.Array:
		if b.Kind() != reflect.Slice && b.Kind() != reflect.Array {
			return false
		}
		if a.Len() != b.Len() {
			return false
		}
		for i := 0; i < a.Len(); i++ {
			if !valuesEqual(a.Index(i), b.Index(i)) {
				return false
			}
		}
		return true
	case reflect.Map:
		if b.Kind() != reflect.Map || a.Len() != b.Len() {
			return false
		}
		for _, key := range a.MapKeys() {
			bv := b.MapIndex(key)
			if !bv.IsValid() {
				// otto and encoding/json both use string keys; fall back to
				// a linear search if key types differ but print the same.
				bv = mapIndexLoose(b, key)
			}
			if !bv.IsValid() || !valuesEqual(a.MapIndex(key), bv) {
				return false
			}
		}
		return true
	}

	if a.Type() == b.Type() {
		return reflect.DeepEqual(a.Interface(), b.Interface())
	}
	if a.Kind() == b.Kind() && a.Kind() == reflect.String {
		return a.String() == b.String()
	}
	if a.Kind() == b.Kind() && a.Kind() == reflect.Bool {
		return a.Bool() == b.Bool()
	}
	return false
}

func unwrapInterface(v reflect.Value) reflect.Value {
	for v.IsValid() && v.Kind() == reflect.Interface {
		if v.IsNil() {
			return v
		}
		v = v.Elem()
	}
	return v
}

func isNilable(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return true
	}
	return false
}

func isNumber(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}
	return false
}

func toFloat(v reflect.Value) float64 {
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return float64(v.Uint())
	default:
		return v.Float()
	}
}

func mapIndexLoose(m, key reflect.Value) reflect.Value {
	want := keyString(key)
	for _, k := range m.MapKeys() {
		if keyString(k) == want {
			return m.MapIndex(k)
		}
	}
	return reflect.Value{}
}

func keyString(v reflect.Value) string {
	v = unwrapInterface(v)
	if v.Kind() == reflect.String {
		return v.String()
	}
	return ""
}
