package main

import "testing"

func TestMaxPathSum(t *testing.T) {
	tests := []struct {
		name   string
		input  *TreeNode
		output int
	}{
		{
			name: "Example2",
			input: &TreeNode{
				Val: -10,
				Left: &TreeNode{
					Val:   9,
					Left:  nil,
					Right: nil,
				},
				Right: &TreeNode{
					Val: 20,
					Left: &TreeNode{
						Val:   15,
						Left:  nil,
						Right: nil,
					},
					Right: &TreeNode{
						Val:   7,
						Left:  nil,
						Right: nil,
					},
				},
			},
			output: 42,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			res := maxPathSum(test.input)
			if res != test.output {
				t.Errorf("Expected %d but got %d", test.output, res)
			}
		})
	}
}
