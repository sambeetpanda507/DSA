package main

import (
	"testing"
)

func TestMaxDepth(t *testing.T) {
	tests := []struct {
		name   string
		root   *TreeNode
		output int
	}{
		{
			name: "Example1",
			root: &TreeNode{
				Val: 1,
				Left: &TreeNode{
					Val:   2,
					Left:  nil,
					Right: nil,
				},
				Right: &TreeNode{
					Val:   2,
					Left:  nil,
					Right: nil,
				},
			},
			output: 2,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ans := maxDepth(test.root)
			if ans != test.output {
				t.Errorf("%s: Expected %d but got %d\n", test.name, test.output, ans)
			}
		})
	}
}
