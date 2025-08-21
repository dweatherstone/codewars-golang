package validbraces

import "testing"

func TestValidBraces(t *testing.T) {
	tests := []struct {
		input string
		want bool
	} {
		{"(){}[]", true},
		{"([{}])", true},
		{"(}", false},
		{"[(])", false},
		{"[({})](]", false},
	}

	for _, tt := range tests {
		got := ValidBraces(tt.input)
		if got != tt.want {
			t.Errorf("ValidBraces(%q) = %v; want %v", tt.input, got, tt.want)
		}
	}
}