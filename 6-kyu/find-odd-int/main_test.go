package findoddint

import "testing"

func TestFindOdd(t *testing.T) {
	tests := []struct {
		input []int
		want int
	} {
		{[]int{7}, 7},
		{[]int{0}, 0},
		{[]int{1,1,2}, 2},
		{[]int{0,1,0,1,0}, 0},
		{[]int{1,2,2,3,3,3,4,3,3,3,2,2,1}, 4},
	}

	for _, tt := range tests {
		got := FindOdd(tt.input)
		if got != tt.want {
			t.Errorf("FindOdd(%q) = %q; want %q", tt.input, got, tt.want)
		}
	}
}