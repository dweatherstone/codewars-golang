package main

import "testing"

func TestSpinWords(t *testing.T) {
	tests := []struct {
		input string
		want string
	} {
		{"Hey fellow warriors", "Hey wollef sroirraw"},
		{"This is a test", "This is a test"},
		{"This is another test", "This is rehtona test"},
	}

	for _, tt := range tests {
		got := SpinWords(tt.input)
		if got != tt.want {
			t.Errorf("SpinWords(%q) = %q; want %q", tt.input, got, tt.want)
		}
	}
}