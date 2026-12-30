package main

import (
	"fmt"
	"slices"
)

/*
Given an array of meeting time interval objects consisting of start and end times [(start_1,end_1),(start_2,end_2),...] (start_i < end_i), find the minimum number of rooms required to schedule all meetings without any conflicts.

Note: (0,8),(8,10) is NOT considered a conflict at 8.

Example 1:
Input: intervals = [(0,40),(5,10),(15,20)]
Output: 2
Explanation:
room1: (0,40)
room2: (5,10),(15,20)

Example 2:
Input: intervals = [(4,9)]
Output: 1
*/

func minMeetingRooms(intervals [][]int) int {
	n := len(intervals)
	start := make([]int, n)
	end := make([]int, n)
	for i := 0; i < n; i++ {
		start[i] = intervals[i][0]
		end[i] = intervals[i][1]
	}

	slices.Sort(start)
	slices.Sort(end)

	count, res := 0, 0
	s, e := 0, 0

	for s < n {
		if start[s] < end[e] {
			count++
			s++
		} else {
			count--
			e++
		}
		res = max(res, count)
	}
	return res
}

func main() {
	intervals := [][]int{{1, 2}, {2, 3}, {3, 4}, {1, 3}}
	fmt.Println(minMeetingRooms(intervals))

	intervals = [][]int{{1, 2}, {1, 2}, {1, 2}}
	fmt.Println(minMeetingRooms(intervals))
}

