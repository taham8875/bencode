package bencode

import "testing"

func TestEncode(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected string
		wantErr  bool
	}{
		// Strings
		{"string", "spam", "4:spam", false},
		{"empty string", "", "0:", false},
		{"byte slice", []byte("test"), "4:test", false},

		// Integers
		{"positive int", 3, "i3e", false},
		{"negative int", -3, "i-3e", false},
		{"zero", 0, "i0e", false},
		{"large int64", int64(9223372036854775807), "i9223372036854775807e", false},

		// Lists
		{"empty list", []interface{}{}, "le", false},
		{"string list", []interface{}{"spam", "eggs"}, "l4:spam4:eggse", false},
		{"int list", []interface{}{1, 2, 3}, "li1ei2ei3ee", false},
		{"mixed list", []interface{}{"spam", 42}, "l4:spami42ee", false},
		{"nested list", []interface{}{[]interface{}{"inner"}}, "ll5:inneree", false},

		// Dictionaries
		{"empty dict", map[string]interface{}{}, "de", false},
		{"simple dict", map[string]interface{}{"cow": "moo", "spam": "eggs"}, "d3:cow3:moo4:spam4:eggse", false},
		{"dict with list", map[string]interface{}{"spam": []interface{}{"a", "b"}}, "d4:spaml1:a1:bee", false},
		{"nested dict", map[string]interface{}{"outer": map[string]interface{}{"inner": "value"}}, "d5:outerd5:inner5:valueee", false},
		{"dict key sorting", map[string]interface{}{"zebra": "z", "apple": "a"}, "d5:apple1:a5:zebra1:ze", false},

		// Spec examples
		{"spec publisher", map[string]interface{}{
			"publisher":          "bob",
			"publisher-webpage":  "www.example.com",
			"publisher.location": "home",
		}, "d9:publisher3:bob17:publisher-webpage15:www.example.com18:publisher.location4:homee", false},

		// Error cases
		{"nil", nil, "", true},
		{"float", 3.14, "", true},
		{"bool", true, "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Encode(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Encode() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && string(result) != tt.expected {
				t.Errorf("Encode() = %q, want %q", string(result), tt.expected)
			}
		})
	}
}
