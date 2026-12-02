package main

import "testing"

func TestContainsDuplicate(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		output bool
	}{
		{name: "Example 1", nums: []int{1, 2, 3, 1}, output: true},
		{name: "Example 2", nums: []int{1, 2, 3, 4}, output: false},
		{name: "Example 3", nums: []int{1, 1, 1, 3, 3, 4, 3, 2, 4, 2}, output: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res := containsDuplicate(test.nums)
			if test.output != res {
				t.Errorf("containsDuplicate(%v) = %t", test.nums, res)
			}
		})
	}
}
