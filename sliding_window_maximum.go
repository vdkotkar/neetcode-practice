package main

import "fmt"

/*
You are given an array of integers nums, there is a sliding window of size k which is moving from the very left of the array to the very right. You can only see the k numbers in the window. Each time the sliding window moves right by one position.

Return the max sliding window.

Example 1:

Input: nums = [1,3,-1,-3,5,3,6,7], k = 3
Output: [3,3,5,5,6,7]
Explanation: 
Window position                Max
---------------               -----
[1  3  -1] -3  5  3  6  7       3
 1 [3  -1  -3] 5  3  6  7       3
 1  3 [-1  -3  5] 3  6  7       5
 1  3  -1 [-3  5  3] 6  7       5
 1  3  -1  -3 [5  3  6] 7       6
 1  3  -1  -3  5 [3  6  7]      7

Example 2:

Input: nums = [1], k = 1
Output: [1]
*/

func maxSlidingWindow(nums []int, k int) []int {
	if len(nums) == 0 || k <= 0 {
		return nil
	}

	result := make([]int, 0, len(nums)-k+1)
	deque := make([]int, 0, k) // Stores values

	for i := 0; i < len(nums); i++ {
		// 1. Remove out-of-bounds value from the front
		if i >= k && len(deque) > 0 && deque[0] == nums[i-k] {
			deque = deque[1:]
		}

		// 2. Pop strictly smaller values from the back (keep duplicates!)
		for len(deque) > 0 && deque[len(deque)-1] < nums[i] {
			deque = deque[:len(deque)-1]
		}

		// 3. Push current value
		deque = append(deque, nums[i])

		// 4. Record the maximum
		if i >= k-1 {
			result = append(result, deque[0])
		}
	}

	return result
}

func main() {
	nums := []int{1, 3, -1, -3, 5, 3, 6, 7}
	k := 3
	fmt.Println(maxSlidingWindow(nums, k)) // Output: [3 3 5 5 6 7]
}
