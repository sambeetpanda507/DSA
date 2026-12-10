package main

func main() {

}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func maxPathSum(root *TreeNode) int {
	res := root.Val
	var dfs func(root *TreeNode) int
	dfs = func(root *TreeNode) int {
		if root == nil {
			return 0
		}

		leftMax := max(0, dfs(root.Left))
		rightMax := max(0, dfs(root.Right))
		sumWithoutSplit := root.Val + max(leftMax, rightMax)
		sumWithSplit := root.Val + leftMax + rightMax
		res = max(res, sumWithSplit)
		return sumWithoutSplit
	}

	dfs(root)
	return res
}
