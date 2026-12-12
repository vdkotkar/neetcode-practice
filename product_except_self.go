package main

import "fmt"

/*
Given an integer array nums, return an array answer such that answer[i] is equal to the product of all the elements of nums except nums[i].

The product of any prefix or suffix of nums is guaranteed to fit in a 32-bit integer.

You must write an algorithm that runs in O(n) time and without using the division operation.

Example 1:

Input: nums = [1,2,3,4]
Output: [24,12,8,6]
Example 2:

Input: nums = [-1,1,0,-3,3]
Output: [0,0,9,0,0]
*/


// This is the most optimal solution. Another solution is to have 2 more arrays apart from result array.
// 1 array will keep product of elements from left side like [1, 2, 6, 24] for [1, 2 ,3, 4] example and another one from right side like
// [24, 24, 12, 4]. If we want to take result say for index 1 which is 2 in above example, we will multiply index 0 of array1 and index2 of
// array 2. SO answer will be 1 * 12 = 12. This way we can calculate result for all result array. Default value 1 for index 0 and index n-1 for
// their left and right product value calculations.
func productExceptSelf(nums []int) []int {
	n := len(nums)
	res := make([]int, n)

	// Pass 1: Calculate prefix products (product of all elements to the left)
	prefix := 1
	for i := 0; i < n; i++ {
		res[i] = prefix
		prefix *= nums[i]
	}

	// Pass 2: Multiply by suffix products (product of all elements to the right)
	suffix := 1
	for i := n - 1; i >= 0; i-- {
		res[i] *= suffix
		suffix *= nums[i]
	}

	return res
}

func main() {
	nums := []int{1, 2, 3, 4}
	fmt.Println(productExceptSelf(nums)) // Output: [24 12 8 6]
}

