package main

import (
	"fmt"
)

/*
Given an unsorted array of integers nums, return the length of the longest consecutive elements sequence.

You must write an algorithm that runs in O(n) time.

Example 1:

Input: nums = [100,4,200,1,3,2]
Output: 4
Explanation: The longest consecutive elements sequence is [1, 2, 3, 4]. Therefore its length is 4.
*/

func longestConsecutive(nums []int) int {
	numsMap := make(map[int]bool, len(nums))
	for _, num := range nums {
		numsMap[num] = true
	}
	fmt.Println(numsMap)

	longest := 0
	for _, num := range nums {
		if numsMap[num-1] {
			continue
		} else {
			lcs := 1
			tempNum := num
			for {
				if numsMap[tempNum+1] {
					lcs++
					tempNum++
				} else {
					break
				}
			}
			if lcs > longest {
				longest = lcs
			}
		}
	}

	return longest
}

func main() {
	nums := []int{100, 4, 200, 1, 3, 2}
	//nums := []int{1, 0, 1, 2}
	lcs := longestConsecutive(nums)
	fmt.Println(lcs)
}

