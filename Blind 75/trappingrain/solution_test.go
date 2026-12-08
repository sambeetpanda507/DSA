package main

import "testing"

func TestTrap(t *testing.T) {
	tests := []struct {
		name   string
		height []int
		want   int
	}{
		{name: "Example 1", height: []int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1}, want: 6},
		{name: "Example 2", height: []int{4, 2, 0, 3, 2, 5}, want: 9},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			out := trap(test.height)
			if out != test.want {
				t.Errorf("trap(%d) = %d", test.height, out)
			}
		})
	}
}
