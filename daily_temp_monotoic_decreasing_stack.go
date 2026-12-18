package main

import "fmt"

/*
Given an array of integers temperatures represents the daily temperatures, return an array answer such that answer[i] is the number of days you have to wait after the ith day to get a warmer temperature. If there is no future day for which this is possible, keep answer[i] == 0 instead.

Example 1:

Input: temperatures = [73,74,75,71,69,72,76,73]
Output: [1,1,4,2,1,1,0,0]
Example 2:

Input: temperatures = [30,40,50,60]
Output: [1,1,1,0]
Example 3:

Input: temperatures = [30,60,90]
Output: [1,1,0]
*/
func dailyTemperatures(temperatures []int) []int {
	n := len(temperatures)
	answer := make([]int, n)
	// Stack stores indices of days waiting for a warmer temperature
	stack := make([]int, 0, n)

	for currDay, currTemp := range temperatures {
		// While current day is warmer than the day at the top of the stack
		for len(stack) > 0 && currTemp > temperatures[stack[len(stack)-1]] {
			prevDay := stack[len(stack)-1]
			stack = stack[:len(stack)-1] // Pop
			answer[prevDay] = currDay - prevDay
		}
		stack = append(stack, currDay) // Push
	}

	return answer
}

func main() {
	temp := []int{73, 74, 75, 71, 69, 72, 76, 73}
	fmt.Println(dailyTemperatures(temp))
}
