package main

import (
	"fmt"
)

/*
You are given an array of integers nums and an integer target, return indices of the two numbers such that they add up to target.

You may assume that each input would have exactly one solution, and you may not use the same element twice.

You can return the answer in any order.

Example 1:

Input: nums = [2,7,11,15], target = 9

Output: [0,1]

Explanation:

The sum of nums[0] and nums[1] is 2 + 7 = 9, which equals the target. Therefore, the indices [0, 1] are returned.
*/

func twoSums(nums []int, target int) []int {
	// One easy solution would be to iterate over all array once and add number -> index in a map.
	// In second iteration, check if target - value_at_index exists in the map, if so return both indices.
	// If not, move to next number.
	// This requires extra memory of O(n) and time complexity will be O(n).
	// Other solution without requiring extra memory is to keep left and right index in array and keep moving
	// those arrays based on the target until we get the solution. Note that the array is sorted.
	l := 0
	r := len(nums) - 1
	indices := make([]int, 0, 2)

	for l < r {
		if nums[l]+nums[r] == target {
			indices = append(indices, l, r)
			return indices
		} else if nums[l]+nums[r] > target {
			// Need a smaller sum, move right pointer left
			r--
		} else if nums[l]+nums[r] < target {
			// Need a larger sum, move left pointer right
			l++
		}
	}

	return nil
}

func main() {
	nums := []int{1, 3, 4, 5, 7, 10, 11}
	target := 9
	index := twoSums(nums, target)
	fmt.Println(index)
}

