package main

import (
	"fmt"
	"slices"
)

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func main() {
	preorder := []int{3, 9, 20, 15, 7}
	inorder := []int{9, 3, 15, 20, 7}
	answer := buildTree(preorder, inorder)
	fmt.Printf("answer = %v", answer)
}

func buildTree(preorder []int, inorder []int) *TreeNode {
	if len(inorder) == 0 {
		return nil
	}

	tree := &TreeNode{}
	tree.Val = preorder[0]
	i := slices.Index(inorder, tree.Val)
	tree.Left = buildTree(preorder[1:i+1], inorder[0:i])
	tree.Right = buildTree(preorder[i+1:], inorder[i+1:])
	return tree
}
