package main

func main() {

}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func maxPathSum(root *TreeNode) int {
	if root == nil {
		return 0
	}

	leftSum := max(0, maxPathSum(root.Left))
	rightSum := max(0, maxPathSum(root.Right))
	allSum := root.Val + leftSum + rightSum
	return
}
