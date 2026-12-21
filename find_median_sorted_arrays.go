package main

import (
	"fmt"
	"math"
)

// Need to revisit this question, it is difficult one
/*
Given two sorted arrays nums1 and nums2 of size m and n respectively, return the median of the two sorted arrays.

The overall run time complexity should be O(log (m+n)).

Example 1:
Input: nums1 = [1,3], nums2 = [2]
Output: 2.00000
Explanation: merged array = [1,2,3] and median is 2.

Example 2:
Input: nums1 = [1,2], nums2 = [3,4]
Output: 2.50000
Explanation: merged array = [1,2,3,4] and median is (2 + 3) / 2 = 2.5.
*/

func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	// Always binary search the smaller array to keep time complexity O(log(min(m, n)))
	if len(nums1) > len(nums2) {
		return findMedianSortedArrays(nums2, nums1)
	}

	m, n := len(nums1), len(nums2)
	low, high := 0, m

	for low <= high {
		// Partition indices: i elements from nums1, j elements from nums2 in the left half
		i := (low + high) / 2
		j := (m+n+1)/2 - i

		// Boundary values around the partition (use +/- MaxInt for empty sides)
		maxLeft1 := math.MinInt
		if i > 0 {
			maxLeft1 = nums1[i-1]
		}
		minRight1 := math.MaxInt
		if i < m {
			minRight1 = nums1[i]
		}

		maxLeft2 := math.MinInt
		if j > 0 {
			maxLeft2 = nums2[j-1]
		}
		minRight2 := math.MaxInt
		if j < n {
			minRight2 = nums2[j]
		}

		// Check if every element on the left is <= every element on the right
		if maxLeft1 <= minRight2 && maxLeft2 <= minRight1 {
			if (m+n)%2 == 0 {
				leftMax := max(maxLeft1, maxLeft2)
				rightMin := min(minRight1, minRight2)
				return float64(leftMax+rightMin) / 2.0
			}
			return float64(max(maxLeft1, maxLeft2))
		} else if maxLeft1 > minRight2 {
			// Too far right in nums1; move left
			high = i - 1
		} else {
			// Too far left in nums1; move right
			low = i + 1
		}
	}

	return 0.0
}

func main() {
	fmt.Println(findMedianSortedArrays([]int{1, 3}, []int{2}))    // Output: 2
	fmt.Println(findMedianSortedArrays([]int{1, 2}, []int{3, 4})) // Output: 2.5
}

