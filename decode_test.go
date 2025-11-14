package bencode

import (
	"reflect"
	"testing"
)

func TestDecode(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected interface{}
		wantErr  bool
	}{
		// Strings
		{"string", "4:spam", "spam", false},
		{"empty string", "0:", "", false},
		{"longer string", "11:hello world", "hello world", false},

		// Integers
		{"positive int", "i3e", int64(3), false},
		{"negative int", "i-3e", int64(-3), false},
		{"zero", "i0e", int64(0), false},
		{"large int", "i9223372036854775807e", int64(9223372036854775807), false},

		// Lists
		{"empty list", "le", []interface{}{}, false},
		{"string list", "l4:spam4:eggse", []interface{}{"spam", "eggs"}, false},
		{"int list", "li1ei2ei3ee", []interface{}{int64(1), int64(2), int64(3)}, false},
		{"mixed list", "l4:spami42ee", []interface{}{"spam", int64(42)}, false},
		{"nested list", "ll5:inneree", []interface{}{[]interface{}{"inner"}}, false},

		// Dictionaries
		{"empty dict", "de", map[string]interface{}{}, false},
		{"simple dict", "d3:cow3:moo4:spam4:eggse", map[string]interface{}{"cow": "moo", "spam": "eggs"}, false},
		{"dict with list", "d4:spaml1:a1:bee", map[string]interface{}{"spam": []interface{}{"a", "b"}}, false},
		{"dict with int", "d3:agei25ee", map[string]interface{}{"age": int64(25)}, false},
		{"nested dict", "d5:outerd5:inner5:valueee", map[string]interface{}{"outer": map[string]interface{}{"inner": "value"}}, false},

		// Spec examples
		{"spec publisher", "d9:publisher3:bob17:publisher-webpage15:www.example.com18:publisher.location4:homee",
			map[string]interface{}{
				"publisher":          "bob",
				"publisher-webpage":  "www.example.com",
				"publisher.location": "home",
			}, false},

		// Error cases - invalid format
		{"invalid string missing colon", "4spam", nil, true},
		{"invalid string wrong length", "5:spam", nil, true},
		{"invalid int no ending", "i3", nil, true},
		{"invalid int leading zero", "i03e", nil, true},
		{"invalid int negative zero", "i-0e", nil, true},
		{"invalid list no ending", "l4:spam", nil, true},
		{"invalid dict no ending", "d3:key", nil, true},
		{"invalid dict non-string key", "di1e5:valuee", nil, true},
		{"empty input", "", nil, true},
		{"invalid prefix", "x123", nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Decode([]byte(tt.input))
			if (err != nil) != tt.wantErr {
				t.Errorf("Decode() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("Decode() = %v, want %v", result, tt.expected)
			}
		})
	}
}
