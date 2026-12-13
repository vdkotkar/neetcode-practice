package main

import "fmt"

/*
Given n non-negative integers representing an elevation map where the width of each bar is 1, compute how much water it can trap after raining.

Example 1:
Input: height = [0,1,0,2,1,0,1,3,2,1,2,1]
Output: 6
Explanation: The above elevation map (black section) is represented by array [0,1,0,2,1,0,1,3,2,1,2,1]. In this case, 6 units of rain water (blue section) are being trapped.

Example 2:
Input: height = [4,2,0,3,2,5]
Output: 9
*/

func trapPrefixSuffix(height []int) int {
	n := len(height)
	if n == 0 {
		return 0
	}

	/* to calulate water trapped at each level, we need to check leftmax and rightmax height
	   and get the min of that - own height, and final value will be sum of all values trapped. */
	leftMax := make([]int, n)
	rightMax := make([]int, n)

	leftMax[0] = height[0]
	for i := 1; i < n; i++ {
		leftMax[i] = max(leftMax[i-1], height[i])
	}

	rightMax[n-1] = height[n-1]
	for i := n - 2; i >= 0; i-- {
		rightMax[i] = max(rightMax[i+1], height[i])
	}

	water := 0
	for i := 0; i < n; i++ {
		water += min(leftMax[i], rightMax[i]) - height[i]
	}

	return water
}

func main() {
	fmt.Println(trapPrefixSuffix([]int{0, 1, 0, 2, 1, 0, 1, 3, 2, 1, 2, 1})) // Output: 6
}

