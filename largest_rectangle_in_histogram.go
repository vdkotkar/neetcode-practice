package main

import "fmt"

/*
Given an array of integers heights representing the histogram's bar height where the width of each bar is 1, return the area of the largest rectangle in the histogram.

Example 1:
Input: heights = [2,1,5,6,2,3]
Output: 10
Explanation: The above is a histogram where width of each bar is 1.
The largest rectangle is shown in the red area, which has an area = 10 units.

Example 2:
Input: heights = [2,4]
Output: 4
*/

func largestRectangleArea(heights []int) int {
	n := len(heights)
	if n == 0 {
		return 0
	}

	leftBound := make([]int, n)  // First index to the left strictly shorter than heights[i]
	rightBound := make([]int, n) // First index to the right strictly shorter than heights[i]

	// 1. Compute left boundaries using jump pointers
	leftBound[0] = -1
	for i := 1; i < n; i++ {
		p := i - 1
		// If bar p is taller or equal, jump straight to its left boundary!
		for p >= 0 && heights[p] >= heights[i] {
			p = leftBound[p]
		}
		leftBound[i] = p
	}

	// 2. Compute right boundaries using jump pointers
	rightBound[n-1] = n
	for i := n - 2; i >= 0; i-- {
		p := i + 1
		// If bar p is taller or equal, jump straight to its right boundary!
		for p < n && heights[p] >= heights[i] {
			p = rightBound[p]
		}
		rightBound[i] = p
	}

	// 3. Calculate max area
	maxArea := 0
	for i := 0; i < n; i++ {
		width := rightBound[i] - leftBound[i] - 1
		area := heights[i] * width
		if area > maxArea {
			maxArea = area
		}
	}

	return maxArea
}

func main() {
	heights := []int{2, 1, 5, 6, 2, 3}
	fmt.Println("Largest Rectangle Area:", largestRectangleArea(heights)) // Output: 10
}
