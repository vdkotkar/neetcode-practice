package main

import "fmt"

/*
Given two strings s and t of lengths m and n respectively, return the minimum window substring of s such that every character in t (including duplicates) is included in the window. If there is no such substring, return the empty string "".

The testcases will be generated such that the answer is unique.

Example 1:

Input: s = "ADOBECODEBANC", t = "ABC"
Output: "BANC"
Explanation: The minimum window substring "BANC" includes 'A', 'B', and 'C' from string t.
Example 2:

Input: s = "a", t = "a"
Output: "a"
Explanation: The entire string s is the minimum window.
Example 3:

Input: s = "a", t = "aa"
Output: ""
Explanation: Both 'a's from t must be included in the window.
Since the largest window of s only has one 'a', return empty string.
*/

func minWindow(s string, t string) string {
	if len(t) > len(s) || len(t) == 0 {
		return ""
	}

	// ASCII frequency arrays for target characters and current window
	var need [128]int
	var window [128]int

	for i := 0; i < len(t); i++ {
		need[t[i]]++
	}

	left := 0
	matched := 0 // Number of characters from t matched so far
	minLen := len(s) + 1
	minStart := 0

	for right := 0; right < len(s); right++ {
		rightChar := s[right]
		window[rightChar]++

		// Increment matched count only if we still need this character
		if window[rightChar] <= need[rightChar] {
			matched++
		}

		// Once all characters from t are in the window, shrink from the left
		for matched == len(t) {
			windowLen := right - left + 1
			if windowLen < minLen {
				minLen = windowLen
				minStart = left
			}

			leftChar := s[left]
			window[leftChar]--

			// If removing leftChar drops its count below what's needed, window becomes invalid
			if window[leftChar] < need[leftChar] {
				matched--
			}
			left++
		}
	}

	if minLen > len(s) {
		return ""
	}

	return s[minStart : minStart+minLen]
}

func main() {
	fmt.Println(minWindow("ADOBECODEBANC", "ABC")) // Output: "BANC"
	fmt.Println(minWindow("a", "a"))               // Output: "a"
	fmt.Println(minWindow("a", "aa"))              // Output: ""
}

