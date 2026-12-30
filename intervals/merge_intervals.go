package main

import (
	"cmp"
	"fmt"
	"slices"
)

/*
Given an array of intervals where intervals[i] = [starti, endi], merge all overlapping intervals, and return an array of the non-overlapping intervals that cover all the intervals in the input.

Example 1:
Input: intervals = [[1,3],[2,6],[8,10],[15,18]]
Output: [[1,6],[8,10],[15,18]]
Explanation: Since intervals [1,3] and [2,6] overlap, merge them into [1,6].

Example 2:
Input: intervals = [[1,4],[4,5]]
Output: [[1,5]]
Explanation: Intervals [1,4] and [4,5] are considered overlapping.

Example 3:
Input: intervals = [[4,7],[1,4]]
Output: [[1,7]]
Explanation: Intervals [1,4] and [4,7] are considered overlapping.
*/

func merge(intervals [][]int) [][]int {
	if len(intervals) <= 1 {
		return intervals
	}

	// 1. Sort intervals by start time
	slices.SortFunc(intervals, func(a, b []int) int {
		return cmp.Compare(a[0], b[0])
	})

	// 2. Initialize result with the first interval
	res := [][]int{intervals[0]}

	// 3. Iterate and merge overlapping intervals
	for _, interval := range intervals[1:] {
		last := res[len(res)-1]
		if last[1] >= interval[0] {
			// Overlap exists: extend the end time of the last merged interval
			last[1] = max(last[1], interval[1])
		} else {
			// No overlap: append the current interval
			res = append(res, interval)
		}
	}

	return res
}

func main() {
	intervals := [][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}
	fmt.Println(merge(intervals))

	intervals = [][]int{{4, 7}, {1, 4}}
	fmt.Println(merge(intervals))
}

