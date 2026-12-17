package main

import "fmt"

/*
You are given a string s and an integer k. You can choose any character of the string and change it to any other uppercase English character. You can perform this operation at most k times.

Return the length of the longest substring containing the same letter you can get after performing the above operations.

Example 1:

Input: s = "ABAB", k = 2
Output: 4
Explanation: Replace the two 'A's with two 'B's or vice versa.
Example 2:

Input: s = "AABABBA", k = 1
Output: 4
Explanation: Replace the one 'A' in the middle with 'B' and form "AABBBBA".
The substring "BBBB" has the longest repeating letters, which is 4.
There may exists other ways to achieve this answer too.
*/

func characterReplacement(s string, k int) int {
	freq := make(map[byte]int)
	left := 0
	maxLen := 0

	for right := 0; right < len(s); right++ {
		// 1. Add the right character to the window
		freq[s[right]]++

		// 2. Shrink the window from the left until it becomes valid again
		for windowSize(left, right)-mostFrequentCount(freq) > k {
			freq[s[left]]--
			left++
		}

		// 3. Record the largest valid window found
		currentLen := windowSize(left, right)
		if currentLen > maxLen {
			maxLen = currentLen
		}
	}

	return maxLen
}

func windowSize(left, right int) int {
	return right - left + 1
}

// Finds the highest character count currently inside the window
func mostFrequentCount(freq map[byte]int) int {
	highest := 0
	for _, count := range freq {
		if count > highest {
			highest = count
		}
	}
	return highest
}

func main() {
	str := "AABABBA"
	fmt.Println(characterReplacement(str, 2))
}
