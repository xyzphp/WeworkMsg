package main

import "testing"

func TestParseBool(t *testing.T) {
	tests := []struct {
		value string
		want  bool
	}{
		{value: "", want: false},
		{value: "false", want: false},
		{value: "0", want: false},
		{value: "invalid", want: false},
		{value: "true", want: true},
		{value: " TRUE ", want: true},
		{value: "1", want: true},
	}

	for _, test := range tests {
		if got := parseBool(test.value); got != test.want {
			t.Errorf("parseBool(%q) = %t, want %t", test.value, got, test.want)
		}
	}
}
