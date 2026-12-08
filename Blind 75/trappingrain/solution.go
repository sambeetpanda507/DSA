package main

import "fmt"

// func trap(height []int) int {
// 	// Calculate the left max array
// 	leftMax := height[0]
// 	left := make([]int, len(height))
// 	for i := 1; i < len(height); i++ {
// 		left[i] = leftMax
// 		if height[i] > leftMax {
// 			leftMax = height[i]
// 		}
// 	}

// 	// Calculate the right max array
// 	rightMax := height[len(height)-1]
// 	right := make([]int, len(height))
// 	for i := len(height) - 2; i >= 0; i-- {
// 		right[i] = rightMax
// 		if height[i] > rightMax {
// 			rightMax = height[i]
// 		}
// 	}

// 	// Calculate the result
// 	result := 0
// 	for i := 0; i < len(height); i++ {
// 		min := left[i]
// 		if right[i] < min {
// 			min = right[i]
// 		}

// 		units := min - height[i]
// 		if units > 0 {
// 			result += units
// 		}
// 	}

// 	return result
// }

func trap(height []int) int {
	l := 0
	r := len(height) - 1
	lMax := 0
	rMax := 0
	result := 0
	for l < r {
		if height[l] < height[r] {
			if height[l] >= lMax {
				lMax = height[l]
			} else {
				result += lMax - height[l]
			}
			l++
		} else {
			if height[r] >= rMax {
				rMax = height[r]
			} else {
				result += rMax - height[r]
			}
			r--
		}
	}

	return result
}

func main() {
	ans := trap([]int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1})
	fmt.Println(ans)
}
