package main

import (
	"cmp"
	"fmt"
	"slices"
)

/*
Given an array of meeting time intervals consisting of start and end times [(s1,e1),(s2,e2),...] (si < ei), determine if a person could attend all meetings.

Example1
Input: intervals = [(0,30),(5,10),(15,20)]
Output: false
Explanation:
(0,30), (5,10) and (0,30),(15,20) will conflict

Example2
Input: intervals = [(5,8),(9,15)]
Output: true
Explanation:
Two times will not conflict
*/

// Definition of Interval
type Interval struct {
	start, end int
}

/**
 * @param intervals: an array of meeting time intervals
 * @return: if a person could attend all meetings
 */
func CanAttendMeetings(intervals []*Interval) bool {
	slices.SortFunc(intervals, func(a, b *Interval) int {
		return cmp.Compare(a.start, b.start)
	})

	for i := 0; i < len(intervals)-1; i++ {
		if intervals[i].end > intervals[i+1].start {
			return false
		}
	}

	return true
}

func main() {
	intervals := []*Interval{
		{
			start: 0,
			end:   30,
		},
		{
			start: 5,
			end:   10,
		},
		{
			start: 15,
			end:   20,
		},
	}

	fmt.Println(CanAttendMeetings(intervals))
}

